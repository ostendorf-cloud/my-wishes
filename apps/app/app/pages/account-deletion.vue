<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
import { takeMailLink } from '#ui/accounts'
definePageMeta({ layout: 'blank' })
const labels = useAccountLabels()
const { locale } = useI18n()
const { config, expiry, deleted } = useDeletionPreview()
const deadline = computed(() =>
  expiry.value
    ? labels.value.accountDeletion.expires.replace('{date}', formatDateTime(expiry.value, locale.value))
    : '',
)
useHead({ title: () => labels.value.deletion })
const router = useRouter()
const link = shallowRef(await takeMailLink(router, 'deletion'))
const revision = ref(0)
// Opening another link on the same page changes only the fragment.
watch(
  () => router.currentRoute.value.hash,
  async (hash) => {
    if (!hash || hash === '#main') return
    link.value = undefined
    revision.value++
    expiry.value = ''
    link.value = await takeMailLink(router, 'deletion')
    revision.value++
  },
)
</script>
<template>
  <CustomPageFrame kind="reading">
    <section>
      <p v-if="expiry">
        {{ deadline }}
      </p>
      <CustomAccountDeletionPage
        :key="revision"
        :config="config"
        :labels="labels"
        :consequences="labels.warning"
        :link="link"
        @deleted="deleted"
      />
    </section>
  </CustomPageFrame>
</template>
