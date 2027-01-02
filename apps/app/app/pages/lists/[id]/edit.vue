<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
const { t } = useI18n()
const localePath = useLocalePath()
const route = useRoute()
const notify = useNotify()
useHead({ title: () => t('listForm.editTitle') })

const id = computed(() => String(route.params.id))
// Data stays on the page when a later refresh fails, so an open form keeps what was typed.
const { data, status, error, refetch } = useList(() => id.value)
const failure = ref<Failure | null>(null)
const { update } = useListMutations()

async function save(body: Schemas['ListUpdate']) {
  failure.value = null
  try {
    if (Object.keys(body).length) await update.mutateAsync({ id: id.value, body })
    notify.success(t('listForm.saved'))
    await navigateTo(localePath(`/lists/${id.value}`))
  } catch (e) {
    failure.value = describeFailure(e)
  }
}
</script>

<template>
  <CustomPageFrame kind="reading">
    <section class="flex flex-col gap-5">
      <h1 tabindex="-1" class="text-2xl font-semibold outline-none">{{ t('listForm.editTitle') }}</h1>
      <PageState :status="data ? 'success' : status" :error="error" @retry="refetch()">
        <ListForm
          v-if="data"
          :list="data.list"
          :busy="update.isLoading.value"
          :failure="failure"
          @update="save"
        />
      </PageState>
    </section>
  </CustomPageFrame>
</template>
