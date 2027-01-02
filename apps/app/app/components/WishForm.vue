<!-- SPDX-License-Identifier: Apache-2.0 -->
<script setup lang="ts">
// The form of a wish: new or edit. The parent sends the request and reports the failure back.
const props = defineProps<{
  wish?: Schemas['Wish']
  listId: string
  busy: boolean
  failure: Failure | null
}>()
const emit = defineEmits<{
  submit: [values: ReturnType<typeof values>, picture: PictureChange]
  update: [changes: Schemas['WishUpdate'], picture: PictureChange, metadataSaved: () => void]
}>()
const { t, locale } = useI18n()
const { $settings } = useNuxtApp()

const title = ref(props.wish?.title ?? '')
const description = ref(props.wish?.description ?? '')
const url = ref(props.wish?.url ?? '')
const shop = ref(props.wish?.shop ?? '')
const price = ref(centsToInput(props.wish?.price_cents ?? null, locale.value))
const currency = ref(props.wish?.currency ?? 'EUR')
const priority = ref(String(props.wish?.priority ?? 1))
const quantityProblem = ref<string | undefined>()
const quantity = ref(String(props.wish?.quantity ?? 1))
const priceInvalid = ref(false)
const imageId = ref<string | null>(props.wish?.image_id ?? null)
const file = ref<File | null>(null)
const removeCurrent = ref(false)
const pictureLink = ref('')
const fileInput = useTemplateRef<HTMLInputElement>('fileInput')

const imageSrc = useImageUrl()
const { mutateAsync: readLink, isLoading: reading } = useWishPreview()
const link = ref('')
const linkFailure = ref<Failure | null>(null)
// The preview whose values are in the form.
const filled = ref<Schemas['WishPreview'] | null>(null)
const linkMessage = computed(() => {
  if (!filled.value) return null
  if (filled.value.unreadable) return t('wishForm.linkUnreadable')
  const missing = missingFields(filled.value)
  if (missing.length === 0) return t('wishForm.linkDone')
  const labels = new Intl.ListFormat(locale.value).format(missing.map((field) => t(`fields.${field}`)))
  return t('wishForm.linkPartial', { fields: labels })
})
const confirmOpen = ref(false)
let pending: { fields: Partial<FillFields>; preview: Schemas['WishPreview'] } | null = null

function apply(fields: Partial<FillFields>, preview: Schemas['WishPreview']) {
  const image = preview.image_id
  // An unreadable shop says nothing about the picture, so the one in the form stays.
  if (!preview.unreadable) imageId.value = image
  // A picture of the page takes the place of an uploaded one, and so does a file chosen below.
  if (image !== null && props.wish?.has_picture) removeCurrent.value = true
  title.value = fields.title ?? title.value
  shop.value = fields.shop ?? shop.value
  url.value = fields.url ?? url.value
  price.value = fields.price ?? price.value
  currency.value = fields.currency ?? currency.value
  priceInvalid.value = false
  filled.value = preview
}

async function fillFromLink() {
  if (reading.value || link.value.trim() === '') return
  linkFailure.value = null
  filled.value = null
  const asked = link.value.trim()
  try {
    const preview = await readLink(asked)
    const fields = previewFields(preview, title.value, locale.value)
    const current = {
      title: title.value,
      shop: shop.value,
      url: url.value,
      price: price.value,
      currency: currency.value,
    }
    if (replacesInput(current, fields)) {
      pending = { fields, preview }
      confirmOpen.value = true
    } else {
      apply(fields, preview)
    }
  } catch (error) {
    linkFailure.value = describeFailure(error)
    // The wish can still keep the link.
    if (linkFailure.value.code === 'preview_failed' && url.value.trim() === '') url.value = asked
  }
}
function confirmReplace() {
  if (pending) apply(pending.fields, pending.preview)
  pending = null
}

// The picture is a separate request. The form only says what the owner chose.
const pictureId = useId()
const pictureProblemKey = ref<string | null>(null)
const currentSrc = computed(() =>
  props.wish?.has_picture ? ownerPictureUrl($settings.api_url, props.wish.id, props.wish.updated_at) : null,
)
const pictureError = computed(
  () =>
    pictureProblemKey.value ??
    (props.failure?.code === 'payload_too_large' ? 'wishForm.pictureTooBig' : undefined) ??
    props.failure?.fields.picture,
)
function pick(event: Event) {
  const input = event.target as HTMLInputElement
  const chosen = input.files?.[0] ?? null
  pictureProblemKey.value = chosen ? pictureProblem(chosen) : null
  if (pictureProblemKey.value) {
    input.value = ''
    file.value = null
    return
  }
  file.value = chosen
  if (chosen) {
    pictureLink.value = ''
    removeCurrent.value = false
  }
}
// The form holds one choice: a file, a link or the removal.
function typeLink(value: string) {
  pictureLink.value = value
  if (value === '') return
  file.value = null
  if (fileInput.value) fileInput.value.value = ''
  pictureProblemKey.value = null
  removeCurrent.value = false
}
function removePicture() {
  pictureLink.value = ''
  removeCurrent.value = true
}

const priorities = computed(() => [
  { value: '0', label: t('wishForm.priorityIdea') },
  { value: '1', label: t('wishForm.priorityNormal') },
  { value: '2', label: t('wishForm.priorityMost') },
])

function values(cents: number | null) {
  return {
    title: title.value.trim(),
    description: description.value.trim(),
    url: url.value.trim(),
    shop: shop.value.trim(),
    price_cents: cents,
    currency: currency.value.trim().toUpperCase() || 'EUR',
    priority: Number(priority.value),
    quantity: Number(quantity.value),
    image_id: imageId.value,
  }
}
let baseline = values(inputToCents(price.value) ?? null)

function submit() {
  const cents = inputToCents(price.value)
  priceInvalid.value = cents === undefined
  quantityProblem.value = quantityError(quantity.value, 999)
  if (cents === undefined || quantityProblem.value) return
  const picture = { file: file.value, url: pictureLink.value.trim(), remove: removeCurrent.value }
  const current = values(cents)
  if (!props.wish) {
    emit('submit', current, picture)
    return
  }
  const { price_cents, image_id, ...changes } = changedFields(baseline, current)
  emit(
    'update',
    {
      ...changes,
      ...(price_cents === null ? { clear_price: true } : price_cents === undefined ? {} : { price_cents }),
      ...(image_id === undefined ? {} : imageChange(baseline.image_id, image_id)),
    },
    picture,
    () => {
      baseline = current
    },
  )
}
const priceError = computed(() =>
  priceInvalid.value ? 'errors.amountFormat' : failure_(props.failure, 'price_cents'),
)
function failure_(failure: Failure | null, field: string): string | undefined {
  return failure?.fields[field]
}
</script>

<template>
  <form class="flex flex-col gap-5" novalidate @submit.prevent="submit">
    <UiAlert v-if="failure" variant="destructive" role="alert">
      <UiAlertDescription>{{ t(failure.messageKey) }}</UiAlertDescription>
    </UiAlert>
    <fieldset class="flex flex-col gap-3 rounded-lg border p-4">
      <legend class="px-1 text-sm font-medium">{{ t('wishForm.linkLegend') }}</legend>
      <UiAlert v-if="linkFailure" variant="destructive" role="alert">
        <UiAlertDescription>{{ t(linkFailure.messageKey) }}</UiAlertDescription>
      </UiAlert>
      <p v-else-if="linkMessage" class="text-sm" role="status">{{ linkMessage }}</p>
      <div class="flex flex-col gap-3 sm:flex-row sm:items-start">
        <div class="flex-1" @keydown.enter.prevent="fillFromLink">
          <TextField
            v-model="link"
            type="url"
            :label="t('wishForm.linkLabel')"
            :hint="t('wishForm.linkHint')"
            :maxlength="2000"
            :error="linkFailure?.fields.url"
          />
        </div>
        <UiButton
          type="button"
          variant="outline"
          class="min-h-11 sm:mt-6 md:min-h-9"
          :disabled="reading || busy || link.trim() === ''"
          @click="fillFromLink"
        >
          {{ reading ? t('wishForm.linkReading') : t('wishForm.linkButton') }}
        </UiButton>
      </div>
      <div v-if="imageId" class="flex items-center gap-3">
        <img
          :src="imageSrc(imageId)"
          alt=""
          width="96"
          height="96"
          class="size-24 rounded-md border object-cover"
        />
        <UiButton
          type="button"
          variant="outline"
          size="sm"
          class="min-h-11 md:min-h-8"
          @click="imageId = null"
        >
          {{ t('wishForm.imageRemove') }}
        </UiButton>
      </div>
    </fieldset>
    <ConfirmDialog
      v-model:open="confirmOpen"
      :title="t('wishForm.replaceTitle')"
      :description="t('wishForm.replaceText')"
      :confirm-label="t('wishForm.replaceConfirm')"
      :cancel-label="t('common.cancel')"
      :destructive="false"
      @confirm="confirmReplace"
    />
    <TextField
      v-model="title"
      :label="t('fields.title')"
      :maxlength="200"
      required
      :error="failure?.fields.title"
    />
    <TextAreaField
      v-model="description"
      :label="t('fields.description')"
      :maxlength="4000"
      :error="failure?.fields.description"
    />
    <TextField
      v-model="url"
      type="url"
      :label="t('fields.url')"
      :hint="t('fields.urlHint')"
      :maxlength="2000"
      :error="failure?.fields.url"
    />
    <TextField v-model="shop" :label="t('fields.shop')" :maxlength="200" :error="failure?.fields.shop" />
    <div class="grid gap-5 sm:grid-cols-2">
      <TextField
        v-model="price"
        :label="t('fields.price')"
        :hint="t('fields.priceHint')"
        :error="priceError"
      />
      <TextField
        v-model="currency"
        :label="t('fields.currency')"
        :hint="t('fields.currencyHint')"
        :maxlength="3"
        :error="failure?.fields.currency"
      />
      <SelectField v-model="priority" :label="t('fields.priority')" :options="priorities" />
      <TextField
        v-model="quantity"
        type="number"
        :min="1"
        :max="999"
        :label="t('fields.quantity')"
        :error="quantityProblem ?? failure?.fields.quantity"
      />
    </div>
    <UiField :data-invalid="!!pictureError">
      <UiFieldLabel :for="pictureId">{{ t('fields.picture') }}</UiFieldLabel>
      <WishPicture v-if="currentSrc && !removeCurrent" :src="currentSrc" :title="wish?.title ?? ''" />
      <p v-if="removeCurrent" class="text-sm" role="status">{{ t('wishForm.pictureRemoved') }}</p>
      <!-- A plain input: the library input binds its value, which a file input refuses. -->
      <input
        :id="pictureId"
        ref="fileInput"
        type="file"
        :accept="pictureAccept"
        :aria-invalid="!!pictureError"
        :aria-describedby="`${pictureId}-hint${pictureError ? ` ${pictureId}-error` : ''}`"
        class="border-input file:text-foreground focus-visible:border-ring focus-visible:ring-ring/50 aria-invalid:border-destructive aria-invalid:ring-destructive/20 h-9 w-full min-w-0 rounded-md border bg-transparent px-3 py-1 text-base shadow-xs outline-none file:inline-flex file:h-7 file:border-0 file:bg-transparent file:text-sm file:font-medium focus-visible:ring-3 md:text-sm"
        @change="pick"
      />
      <UiFieldDescription :id="`${pictureId}-hint`">{{ t('fields.pictureHint') }}</UiFieldDescription>
      <UiFieldError :id="`${pictureId}-error`" :errors="pictureError ? [t(pictureError)] : []" />
      <div v-if="currentSrc" class="flex flex-wrap gap-2">
        <UiButton
          v-if="!removeCurrent"
          type="button"
          variant="outline"
          size="sm"
          class="min-h-11 md:min-h-8"
          @click="removePicture"
        >
          {{ t('wishForm.pictureRemove') }}
        </UiButton>
        <UiButton
          v-else
          type="button"
          variant="outline"
          size="sm"
          class="min-h-11 md:min-h-8"
          @click="removeCurrent = false"
        >
          {{ t('wishForm.pictureKeep') }}
        </UiButton>
      </div>
    </UiField>
    <!-- No image of the link: the browser loads no foreign address. The server downloads it on save. -->
    <TextField
      :model-value="pictureLink"
      type="url"
      :label="t('fields.pictureUrl')"
      :hint="t('fields.pictureUrlHint')"
      :maxlength="2000"
      :error="failure?.fields.picture_url"
      @update:model-value="typeLink"
    />
    <div class="flex flex-wrap gap-3">
      <UiButton type="submit" :disabled="busy" class="min-h-11 md:min-h-9">
        {{ busy ? t('common.saving') : t('common.save') }}
      </UiButton>
      <UiButton as-child variant="outline" class="min-h-11 md:min-h-9">
        <NuxtLink :to="$localePath(`/lists/${listId}`)">{{ t('common.cancel') }}</NuxtLink>
      </UiButton>
    </div>
  </form>
</template>
