<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
const { t } = useI18n()
const localePath = useLocalePath()
const route = useRoute()
const notify = useNotify()
useHead({ title: () => t('wishForm.editTitle') })

const id = computed(() => String(route.params.id))
// Data stays on the page when a later refresh fails, so an open form keeps what was typed.
const { data, status, error, refetch } = useWishQuery(() => id.value)
const failure = ref<Failure | null>(null)
const { update, setPicture, setPictureFromLink, removePicture } = useWishMutations()

async function save(body: Schemas['WishUpdate'], picture: PictureChange, metadataSaved: () => void) {
  failure.value = null
  try {
    if (Object.keys(body).length) {
      await update.mutateAsync({ id: id.value, body })
      metadataSaved()
    }
    if (picture.file) await setPicture.mutateAsync({ id: id.value, file: picture.file })
    else if (picture.url) await setPictureFromLink.mutateAsync({ id: id.value, url: picture.url })
    else if (picture.remove && data.value?.has_picture) await removePicture.mutateAsync(id.value)
    notify.success(t('wishForm.saved'))
    await navigateTo(localePath(`/lists/${data.value?.list_id ?? ''}`))
  } catch (e) {
    failure.value = describeFailure(e)
  }
}
</script>

<template>
  <CustomPageFrame kind="reading">
    <section class="flex flex-col gap-5">
      <h1 tabindex="-1" class="text-2xl font-semibold outline-none">{{ t('wishForm.editTitle') }}</h1>
      <PageState :status="data ? 'success' : status" :error="error" @retry="refetch()">
        <WishForm
          v-if="data"
          :wish="data"
          :list-id="data.list_id"
          :busy="
            update.isLoading.value ||
            setPicture.isLoading.value ||
            setPictureFromLink.isLoading.value ||
            removePicture.isLoading.value
          "
          :failure="failure"
          @update="save"
        />
      </PageState>
    </section>
  </CustomPageFrame>
</template>
