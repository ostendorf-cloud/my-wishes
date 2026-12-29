# SPDX-License-Identifier: Apache-2.0
"""Installs the chart into a throwaway k3s cluster with the images built from the branch.

The cluster is k3s in one container. It is k3s and not kind on purpose: k3s enforces NetworkPolicy
with kube-router, the controller of production, and a new pod waits about two seconds before
kube-router lets it through a policy. The default network of kind (kindnet) enforces no policy at
all, so a start-up that fails in that gap passes on kind and fails in production.

The check loads the images that `task image` built, starts a PostgreSQL pod from a fixture in the
namespace `my-wishes-database` behind a NetworkPolicy that allows only the namespace `my-wishes`,
proves that the policy blocks a pod of another namespace, creates the Secret the chart reads, and
installs the chart with the NetworkPolicy, the Ingress, the docs and the landing page on. The
install runs with `--wait`, `--wait-for-jobs` and `--rollback-on-failure` (the new name of
`--atomic` in Helm 4), so the migration Job must pass. The check then runs `helm test`, which
calls the app, the API and the landing page through their Services, loads the pages of the app and
the landing page, the health endpoints of the docs and of the API through the Services, and
upgrades twice, with a changed log level and with the container hardening switched off
(`ci/hardening-off.yaml`). Each upgrade runs the migration hook again, and `helm test` runs after
each. A test that did not run, or did not pass, fails the check. The cluster is deleted at the
end, also after a failure. A failure prints the pods, the events and the logs of the migration
Job, the API and the database.

Usage:
    python scripts/chart_install.py "<compose command>"

The container engine is the first word of the Compose command.
"""

from __future__ import annotations

import base64
import os
import platform
import re
import secrets
import shlex
import socket
import subprocess
import sys
import tempfile
import time
from collections.abc import Callable, Sequence
from dataclasses import dataclass
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
CHART = ROOT / "charts" / "my-wishes"
NAMESPACE = "my-wishes"
DATABASE_NAMESPACE = "my-wishes-database"
RELEASE = "my-wishes"
# The cluster image, by tag and digest. The tag is the Kubernetes version of `kubectl` in mise.toml.
K3S_IMAGE = (
    "rancher/k3s:v1.37.4-k3s1@"
    "sha256:df13d70f3ae9f8b4fc60516ef6c78d6f7da7367e41016611ed9a7f2e9b804f9a"
)
# Compose builds these. The engines name them differently (Podman adds localhost/), so the
# check tags each one as localhost/<name>:local and loads that name into the cluster.
BUILT_IMAGES = (
    "my-wishes-api:local",
    "my-wishes-app:local",
    "my-wishes-docs:local",
    "my-wishes-landing:local",
)
POSTGRES_IMAGE = "my-wishes-ci-postgres:local"
IMAGES = tuple(f"localhost/{name}" for name in (*BUILT_IMAGES, POSTGRES_IMAGE))
IMAGE_KEY = "services.postgres.image"
# A registry may have a port. The final path component must still have a tag.
COMPONENT = r"[a-z0-9]+(?:(?:[._]|__|-+)[a-z0-9]+)*"
HOST_LABEL = r"[a-zA-Z0-9](?:[a-zA-Z0-9-]*[a-zA-Z0-9])?"
PIN = re.compile(
    rf"(?:{HOST_LABEL}(?:\.{HOST_LABEL})*(?::[0-9]+)?/)?"
    rf"(?:{COMPONENT}/)*{COMPONENT}"
    r":[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}@sha256:[0-9a-fA-F]{64}"
)


def postgres_image(path: Path) -> str:
    """Read only direct block mappings and a single literal image from Compose."""
    try:
        lines = path.read_text(encoding="utf-8").split("\n")
    except (OSError, UnicodeError) as error:
        raise ValueError(f"{path}: {IMAGE_KEY}: cannot read file: {error}") from error

    block = []
    for number, line in enumerate(lines, 1):
        content = re.sub(r"[ \t]+#.*$", "", line).strip(" \t")
        if content and not content.startswith("#"):
            block.append((number, len(line) - len(line.lstrip(" ")), content))

    parent = 1
    for key in IMAGE_KEY.split("."):
        indent = block[0][1] if block else 0
        found = None
        children = []
        selected = False
        for number, depth, content in block:
            if depth > indent:
                if selected:
                    children.append((number, depth, content))
                continue
            entry = re.fullmatch(r"([\w.-]+)[ \t]*:(?:[ \t]+(.*))?", content)
            if depth < indent or not entry:
                raise ValueError(f"{path}:{number}: {IMAGE_KEY}: expected a block mapping")
            selected = entry[1] == key
            if selected:
                if found is not None:
                    raise ValueError(f"{path}:{number}: {IMAGE_KEY}: duplicate {key}")
                found = (number, entry[2] or "")
        if found is None:
            raise ValueError(f"{path}:{parent}: {IMAGE_KEY}: missing {key}")
        parent, value = found
        if key != "image" and value:
            raise ValueError(f"{path}:{parent}: {IMAGE_KEY}: expected a block mapping")
        block = children

    if len(value) >= 2 and value[0] in ("'", '"') and value[-1] == value[0]:
        value = value[1:-1]
    if block or not PIN.fullmatch(value):
        raise ValueError(
            f"{path}:{parent}: {IMAGE_KEY}: expected literal repo:tag@sha256: and 64 hex digits"
        )
    first, slash, _ = value.partition("/")
    if not slash:
        return "docker.io/library/" + value
    if "." in first or ":" in first or first == "localhost" or first != first.lower():
        return value
    return "docker.io/" + value


Runner = Callable[[Sequence[str]], int]
Capture = Callable[[Sequence[str]], tuple[int, str]]
Writer = Callable[[str, str], None]


@dataclass(frozen=True)
class Step:
    """One command. With expect the output of the command must equal it, with contains it must
    hold it. With retries a failing command runs again after a pause. With write_to the output
    goes to that file, after the text of replace (old, new) is swapped."""

    label: str
    command: list[str]
    expect: str | None = None
    contains: str | None = None
    retries: int = 0
    write_to: str | None = None
    replace: tuple[str, str] | None = None


# The cluster has no ingress controller, so the check loads each address through the Service of the
# component, as the API server proxies it. The columns are the Service, its port, the path and text
# that proves the answer is the one of the chart. The calls of `helm test` reach the API below
# `/api` with the host of the chart.
ADDRESSES = (
    ("app", "http", "/", "<html"),
    ("app", "http", "/config.json", "https://legal.example.test/imprint"),
    ("docs", "http", "/healthz", '"ok"'),
    # The landing page links the app on the host of the chart and the legal pages of the chart.
    ("landing", "http", "/en-US", "https://example.test"),
    ("landing", "http", "/en-US", "https://legal.example.test/privacy"),
    ("landing", "http", "/de-DE/imprint/", "Erika Mustermann"),
    ("api-metrics", "metrics", "/healthz", '"status":"ok"'),
)


def engine_of(compose: str) -> str:
    """Returns the container engine, the first word of the Compose command."""
    return shlex.split(compose)[0]


def save_command(engine: str, image: str, archive: str, machine: str) -> list[str]:
    """Saves one image to an archive. Docker saves only the platform of the cluster: an image
    pulled by digest has no content for the other platforms, and the import would fail."""
    command = [engine, "save", "--output", archive]
    if engine == "docker":
        arch = {"x86_64": "amd64", "amd64": "amd64", "arm64": "arm64", "aarch64": "arm64"}.get(
            machine.lower(), machine
        )
        command += ["--platform", f"linux/{arch}"]
    return [*command, image]


def cluster_name(pid: int) -> str:
    return f"my-wishes-chart-{pid}"


def free_port() -> int:
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        return int(sock.getsockname()[1])


def install_arguments() -> list[str]:
    """The values that point the chart at the local images and at the test Secret, and switch on
    what production has: the NetworkPolicy and the Ingress."""
    values = {
        "host": "example.test",
        "api.image.repository": "localhost/my-wishes-api",
        "api.image.tag": "local",
        "api.image.pullPolicy": "Never",
        "app.image.repository": "localhost/my-wishes-app",
        "app.image.tag": "local",
        "app.image.pullPolicy": "Never",
        "docs.enabled": "true",
        "docs.host": "docs.example.test",
        "docs.image.repository": "localhost/my-wishes-docs",
        "docs.image.tag": "local",
        "docs.image.pullPolicy": "Never",
        "landing.enabled": "true",
        "landing.host": "my-wishes.example.test",
        "landing.image.repository": "localhost/my-wishes-landing",
        "landing.image.tag": "local",
        "landing.image.pullPolicy": "Never",
        "networkPolicyEnabled": "true",
        "ingress.enabled": "true",
        "legal.imprintUrl": "https://legal.example.test/imprint",
        "legal.privacyUrl": "https://legal.example.test/privacy",
        "legal.privacySelfHosting": "true",
        "legal.operator.name": "Erika Mustermann",
        "legal.operator.street": "Musterweg 1",
        "legal.operator.city": "Musterstadt",
        "legal.operator.email": "legal@example.test",
        "database.existingSecret": "my-wishes-database",
        "totp.existingSecret": "my-wishes-totp",
    }
    arguments: list[str] = []
    for key, value in values.items():
        arguments += ["--set", f"{key}={value}"]
    # --set would read the digits as a number, and the schema takes text only.
    return [*arguments, "--set-string", "legal.operator.postalCode=12345"]


def cluster_command(engine: str, name: str, port: int) -> list[str]:
    """Starts k3s. Traefik, the load balancer and the metrics server are off: the check needs none
    of them. The network policy controller, the storage class and the DNS stay on."""
    return [
        engine, "run", "--detach", "--name", name, "--privileged",
        "--tmpfs", "/run", "--tmpfs", "/var/run",
        "--publish", f"127.0.0.1:{port}:6443",
        K3S_IMAGE, "server",
        "--disable=traefik", "--disable=servicelb", "--disable=metrics-server",
        "--tls-san=127.0.0.1", "--write-kubeconfig-mode=644",
    ]  # fmt: skip


def setup_steps(engine: str, name: str, archive_dir: str, port: int, postgres: str) -> list[Step]:
    """The cluster, the images, PostgreSQL behind its policy and the Secrets."""
    kubeconfig = str(Path(archive_dir) / "kubeconfig")
    kubectl = ["kubectl", "--kubeconfig", kubeconfig]
    database = [*kubectl, "--namespace", DATABASE_NAMESPACE]
    namespaced = [*kubectl, "--namespace", NAMESPACE]
    plan = [
        Step("pull the PostgreSQL image", [engine, "pull", postgres]),
        Step("start the cluster", cluster_command(engine, name, port)),
        Step(
            "read the kubeconfig",
            [engine, "exec", name, "cat", "/etc/rancher/k3s/k3s.yaml"],
            retries=60,
            write_to=kubeconfig,
            replace=("https://127.0.0.1:6443", f"https://127.0.0.1:{port}"),
        ),
        Step(
            "wait for the node",
            [*kubectl, "wait", "--for=condition=Ready", "node", "--all", "--timeout=10s"],
            retries=30,
        ),
    ]
    sources = (*BUILT_IMAGES, postgres)
    for source, target in zip(sources, IMAGES, strict=True):
        plan.append(Step(f"tag {target}", [engine, "tag", source, target]))
    for image in IMAGES:
        stem = image.split("/")[-1].split(":")[0]
        archive = str(Path(archive_dir) / (stem + ".tar"))
        plan += [
            Step(f"save {image}", save_command(engine, image, archive, platform.machine())),
            Step(f"copy {image}", [engine, "cp", archive, f"{name}:/tmp/{stem}.tar"]),
            Step(
                f"import {image}",
                [engine, "exec", name, "ctr", "--namespace", "k8s.io", "images", "import",
                 f"/tmp/{stem}.tar"],
            ),
        ]  # fmt: skip
    # The password of the fixture is generated for each run. The fixture takes it from the Secret.
    password = secrets.token_hex(16)
    totp_key = base64.b64encode(secrets.token_bytes(32)).decode()
    database_url = f"postgres://my_wishes:{password}@postgres.{DATABASE_NAMESPACE}:5432/my_wishes?sslmode=disable"
    plan += [
        Step(
            "create the database namespace", [*kubectl, "create", "namespace", DATABASE_NAMESPACE]
        ),
        Step("create the namespace", [*kubectl, "create", "namespace", NAMESPACE]),
        Step(
            "create the PostgreSQL credentials",
            [*database, "create", "secret", "generic", "postgres-credentials"]
            + [f"--from-literal=password={password}"],
        ),
        Step(
            "start PostgreSQL behind its NetworkPolicy",
            [*database, "apply", "--filename", str(CHART / "ci" / "postgres-fixture.yaml")],
        ),
        Step(
            "wait for PostgreSQL",
            [*database, "wait", "--for=condition=Ready", "pod/postgres", "--timeout=180s"],
        ),
        # The policy must hold, or the install proves nothing about it. A pod of another
        # namespace may not reach the database, in a cluster that enforces policies.
        Step(
            "see the policy block a pod of another namespace",
            [
                *kubectl,
                "run",
                "policy-probe",
                "--namespace",
                "default",
                "--rm",
                "--stdin",
                "--restart=Never",
                "--image",
                IMAGES[-1],
                "--image-pull-policy=Never",
                "--command",
                "--",
                "sh",
                "-c",
                f"pg_isready -h postgres.{DATABASE_NAMESPACE} -p 5432 -t 5 || echo blocked",
            ],
            contains="blocked",
        ),  # fmt: skip
        Step(
            "create the database Secret",
            [*namespaced, "create", "secret", "generic", "my-wishes-database"]
            + [f"--from-literal=database-url={database_url}"],
        ),
        Step(
            "create the second factor Secret",
            [*namespaced, "create", "secret", "generic", "my-wishes-totp"]
            + [f"--from-literal=totp-key={totp_key}"],
        ),
    ]
    return plan


def address_steps(kubeconfig: str) -> list[Step]:
    """Loads the addresses through the Services and looks for the settings in them."""
    steps_: list[Step] = []
    for service, port, path, text in ADDRESSES:
        raw = f"/api/v1/namespaces/{NAMESPACE}/services/{RELEASE}-{service}:{port}/proxy{path}"
        steps_.append(
            Step(
                f"load {service} {path}",
                ["kubectl", "--kubeconfig", kubeconfig, "get", "--raw", raw],
                contains=text,
            )
        )
    return steps_


def helm_steps(kubeconfig: str) -> list[Step]:
    """Install, then two upgrades, each followed by the chart tests and a look at their pod."""
    kubectl = ["kubectl", "--kubeconfig", kubeconfig, "--namespace", NAMESPACE]
    base = ["--kubeconfig", kubeconfig, "--namespace", NAMESPACE]
    wait = ["--wait", "--wait-for-jobs", "--rollback-on-failure", "--timeout", "5m"]
    chart_test = ["helm", "test", RELEASE, *base, "--timeout", "3m", "--logs"]
    # The pod of the test hook stays after a pass, so a test that never ran is noticed.
    test_pod = [
        *kubectl,
        "get",
        "pods",
        "--selector",
        "app.kubernetes.io/component=test",
        "--output",
        "jsonpath={.items[*].status.phase}",
    ]
    upgrade = ["helm", "upgrade", RELEASE, str(CHART), *base, *wait, "--reuse-values"]
    return [
        # The pre-install hook runs the migration, against a database behind a policy.
        Step(
            "install the chart",
            ["helm", "install", RELEASE, str(CHART), *base, *wait] + install_arguments(),
        ),
        Step("run the chart tests", chart_test),
        Step("see the chart test pod pass", test_pod, "Succeeded"),
        *address_steps(kubeconfig),
        # The pre-upgrade hook runs the migration again, with a new pod behind the same policy.
        Step("upgrade with a changed log level", [*upgrade, "--set", "api.logLevel=debug"]),
        Step("run the chart tests after the upgrade", chart_test),
        Step("see the chart test pod pass after the upgrade", test_pod, "Succeeded"),
        Step(
            "upgrade with the hardening switched off",
            [*upgrade, "--values", str(CHART / "ci" / "hardening-off.yaml")],
        ),
        Step("run the chart tests with the hardening off", chart_test),
        Step("see the chart test pod pass with the hardening off", test_pod, "Succeeded"),
    ]


def steps(engine: str, name: str, archive_dir: str, port: int, postgres: str) -> list[Step]:
    kubeconfig = str(Path(archive_dir) / "kubeconfig")
    return [*setup_steps(engine, name, archive_dir, port, postgres), *helm_steps(kubeconfig)]


def diagnose_commands(engine: str, name: str, archive_dir: str) -> list[list[str]]:
    """What a person needs after a failure: the pods and Jobs, the events, the description of the
    pods, and the logs of the migration Job, the API and the database."""
    kubectl = ["kubectl", "--kubeconfig", str(Path(archive_dir) / "kubeconfig")]
    mine = [*kubectl, "--namespace", NAMESPACE]
    database = [*kubectl, "--namespace", DATABASE_NAMESPACE]
    return [
        [*kubectl, "get", "pods,jobs,networkpolicies", "--all-namespaces", "--output", "wide"],
        [*mine, "get", "events", "--sort-by", ".lastTimestamp"],
        [*database, "get", "events", "--sort-by", ".lastTimestamp"],
        [*mine, "logs", "--selector", "app.kubernetes.io/component=migrate", "--prefix",
         "--all-containers", "--ignore-errors", "--tail=50"],
        [*mine, "logs", "--selector", "app.kubernetes.io/component=api", "--prefix",
         "--all-containers", "--ignore-errors", "--tail=50"],
        [*mine, "logs", "--selector", "app.kubernetes.io/component=landing", "--prefix",
         "--all-containers", "--ignore-errors", "--tail=50"],
        [*database, "logs", "pod/postgres", "--tail=30"],
        [*mine, "describe", "pods"],
        ["helm", "history", RELEASE, "--kubeconfig", str(Path(archive_dir) / "kubeconfig"),
         "--namespace", NAMESPACE],
        [engine, "logs", "--tail", "40", name],
    ]  # fmt: skip


def run_install(
    engine: str,
    name: str,
    archive_dir: str,
    port: int,
    run: Runner,
    capture: Capture,
    write: Writer,
    pause: Callable[[float], None] = time.sleep,
    compose: Path = ROOT / "compose.yaml",
) -> int:
    """Runs the plan and always deletes the cluster. Returns the exit code."""
    try:
        postgres = postgres_image(compose)
    except ValueError as error:
        print(f"chart_install: {error}", file=sys.stderr)
        return 1

    try:
        for step in steps(engine, name, archive_dir, port, postgres):
            attempts = step.retries + 1
            ok = False
            for attempt in range(attempts):
                if attempt:
                    pause(2)
                if step.write_to is not None:
                    code, output = capture(step.command)
                    ok = code == 0 and output != ""
                    if ok:
                        text = output
                        if step.replace is not None:
                            text = text.replace(*step.replace)
                        write(step.write_to, text)
                elif step.contains is not None:
                    code, output = capture(step.command)
                    ok = code == 0 and step.contains in output
                    if not ok and attempt == attempts - 1:
                        print(
                            f"chart_install: {step.contains!r} is not in the answer",
                            file=sys.stderr,
                        )
                elif step.expect is None:
                    ok = run(step.command) == 0
                else:
                    code, output = capture(step.command)
                    ok = code == 0 and output.strip() == step.expect
                    if not ok and attempt == attempts - 1:
                        print(
                            f"chart_install: expected {step.expect!r}, got {output.strip()!r}",
                            file=sys.stderr,
                        )
                if ok:
                    break
            if not ok:
                print(f"chart_install: failed to {step.label}", file=sys.stderr)
                for diagnose in diagnose_commands(engine, name, archive_dir):
                    print("== diagnosis:", " ".join(diagnose), flush=True)
                    run(diagnose)
                return 1
        print("chart_install: the chart installed, upgraded twice and its tests passed")
        return 0
    finally:
        run([engine, "rm", "--force", "--volumes", name])


def main(argv: list[str]) -> int:
    if len(argv) != 2:
        print("usage: chart_install.py <compose command>", file=sys.stderr)
        return 2
    engine = engine_of(argv[1])

    def run(command: Sequence[str]) -> int:
        print("+", " ".join(command), flush=True)
        return subprocess.run(list(command), check=False).returncode  # noqa: S603

    def capture(command: Sequence[str]) -> tuple[int, str]:
        result = subprocess.run(  # noqa: S603
            list(command), check=False, capture_output=True, text=True
        )
        return result.returncode, result.stdout

    def write(path: str, text: str) -> None:
        Path(path).write_text(text, encoding="utf-8")

    with tempfile.TemporaryDirectory() as archive_dir:
        return run_install(
            engine, cluster_name(os.getpid()), archive_dir, free_port(), run, capture, write
        )


if __name__ == "__main__":
    sys.exit(main(sys.argv))
