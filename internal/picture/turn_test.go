// SPDX-License-Identifier: Apache-2.0

package picture_test

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ostendorf-cloud/my-wishes/internal/picture"
	"github.com/ostendorf-cloud/my-wishes/internal/picture/picturetest"
)

// The tests here hold the one turn of the package, so neither they nor their cases run in parallel:
// the parallel tests of the package run only after them.

func inspect(t *testing.T, data []byte) picture.Image {
	t.Helper()
	img, err := picture.Inspect(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func turnedJPEG(t *testing.T) picture.Image {
	t.Helper()
	return inspect(t, picturetest.JPEGWith(picturetest.CornersJPEG(64, 32), picturetest.JPEGExif(6)))
}

func TestClean_StopsWaitingWhenTheContextEnds(t *testing.T) {
	release := picture.HoldTurn()
	defer release()

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	img := turnedJPEG(t)
	go func() {
		_, err := picture.Clean(ctx, img)
		done <- err
	}()
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, picture.ErrBusy) || !errors.Is(err, context.Canceled) {
			t.Errorf("Clean() error = %v, want ErrBusy and context.Canceled", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Clean() still waits after its context ended")
	}
}

func TestClean_GivesUpAfterTheWait(t *testing.T) {
	defer picture.SetTurnWait(time.Millisecond)()
	release := picture.HoldTurn()
	defer release()

	if _, err := picture.Clean(t.Context(), turnedJPEG(t)); !errors.Is(err, picture.ErrBusy) {
		t.Errorf("Clean() error = %v, want ErrBusy", err)
	}
	// A picture that stands right needs no turn.
	if _, err := picture.Clean(t.Context(), inspect(t, picturetest.JPEG(4, 4))); err != nil {
		t.Errorf("Clean() of a picture that is not turned: %v", err)
	}
}

// An upload that gave up does not decode, also when the turn is free.
func TestClean_DoesNotTurnForAnEndedContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	img := turnedJPEG(t)
	// select picks among the ready cases at random, so one call proves little.
	for range 20 {
		if _, err := picture.Clean(ctx, img); !errors.Is(err, context.Canceled) {
			t.Fatalf("Clean() error = %v, want context.Canceled", err)
		}
	}
	// The turn was given back.
	if _, err := picture.Clean(t.Context(), img); err != nil {
		t.Errorf("Clean() after that: %v", err)
	}
}

// A picture can pass Inspect and still be too large after the turn, so a caller of Clean has to
// answer ErrTooLarge too.
func TestCleanRefusesAPictureThatGrowsWhenTurned(t *testing.T) {
	t.Parallel()
	img, err := picture.Inspect(bytes.NewReader(picturetest.GrowsWhenTurned()))
	if err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}
	if _, err := picture.Clean(t.Context(), img); !errors.Is(err, picture.ErrTooLarge) {
		t.Fatalf("Clean() error = %v, want ErrTooLarge", err)
	}
}
