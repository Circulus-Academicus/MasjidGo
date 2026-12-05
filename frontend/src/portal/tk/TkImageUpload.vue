<script setup lang="ts">
import { ref } from 'vue'

import { MAX_IMAGE_BYTES, validateImage } from './imageUpload'

const props = defineProps<{ modelValue?: string; label: string; hint?: string }>()
const emit = defineEmits<{ 'update:modelValue': [string] }>()

const input = ref<HTMLInputElement | null>(null)
const error = ref('')
const busy = ref(false)
const dragging = ref(false)

const MAX_SIDE = 1280

/**
 * Menggambar ulang gambar ke kanvas lalu menyimpannya sebagai JPEG. Selain mengecilkan ukuran,
 * ini membuang metadata (mis. lokasi GPS) dan data tambahan yang mungkin terselip di file.
 */
async function compress(file: File): Promise<string> {
  const bitmap = await createImageBitmap(file)
  const scale = Math.min(1, MAX_SIDE / Math.max(bitmap.width, bitmap.height))
  const canvas = document.createElement('canvas')
  canvas.width = Math.max(1, Math.round(bitmap.width * scale))
  canvas.height = Math.max(1, Math.round(bitmap.height * scale))

  const ctx = canvas.getContext('2d')
  if (!ctx) throw new Error('canvas')
  ctx.fillStyle = '#fff' // PNG transparan jadi latar putih, bukan hitam
  ctx.fillRect(0, 0, canvas.width, canvas.height)
  ctx.drawImage(bitmap, 0, 0, canvas.width, canvas.height)
  bitmap.close()

  return canvas.toDataURL('image/jpeg', 0.85)
}

async function handle(file: File | undefined) {
  if (!file) return
  error.value = ''
  busy.value = true

  try {
    const head = new Uint8Array(await file.slice(0, 12).arrayBuffer())
    const problem = validateImage(file, head)
    if (problem) {
      error.value = problem
      return
    }

    emit('update:modelValue', await compress(file))
  } catch {
    error.value = 'Gambar tidak bisa dibaca. Coba file lain.'
  } finally {
    busy.value = false
    if (input.value) input.value.value = '' // izinkan memilih file yang sama lagi
  }
}

const onPick = (e: Event) => handle((e.target as HTMLInputElement).files?.[0])
const onDrop = (e: DragEvent) => {
  dragging.value = false
  handle(e.dataTransfer?.files?.[0])
}
const remove = () => {
  error.value = ''
  emit('update:modelValue', '')
}
</script>

<template>
  <div class="img-upload">
    <span class="img-upload-label">{{ label }}</span>

    <div v-if="props.modelValue" class="img-upload-preview">
      <img :src="props.modelValue" alt="Pratinjau gambar yang diunggah" />
      <div class="img-upload-actions">
        <button type="button" @click="input?.click()">Ganti gambar</button>
        <button type="button" class="danger" @click="remove">Hapus</button>
      </div>
    </div>

    <button
      v-else
      type="button"
      :class="['img-upload-drop', { dragging }]"
      :disabled="busy"
      @click="input?.click()"
      @dragover.prevent="dragging = true"
      @dragleave="dragging = false"
      @drop.prevent="onDrop"
    >
      <b>{{ busy ? 'Memproses gambar...' : 'Pilih atau tarik gambar ke sini' }}</b>
      <small>JPG, PNG, atau WebP · maks. {{ MAX_IMAGE_BYTES / 1024 / 1024 }} MB</small>
    </button>

    <input
      ref="input"
      type="file"
      accept="image/jpeg,image/png,image/webp"
      class="img-upload-input"
      aria-label="Pilih file gambar"
      @change="onPick"
    />

    <small v-if="error" class="field-error" role="alert">{{ error }}</small>
    <small v-else-if="hint" class="field-hint">{{ hint }}</small>
  </div>
</template>

<style scoped>
.img-upload {
  display: flex;
  flex-direction: column;
  gap: 7px;
}
.img-upload-label {
  font-size: 12px;
  font-weight: 700;
  color: var(--muted);
}
.img-upload-input {
  display: none;
}
.img-upload-drop {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  padding: 22px 16px;
  border: 1.5px dashed var(--line);
  border-radius: 12px;
  background: #f7f9f7;
  color: var(--ink);
  cursor: pointer;
}
.img-upload-drop:hover,
.img-upload-drop.dragging {
  border-color: var(--green);
  background: var(--pale);
}
.img-upload-drop:disabled {
  opacity: 0.6;
  cursor: progress;
}
.img-upload-drop b {
  font-size: 13px;
}
.img-upload-drop small {
  font-size: 11px;
  color: var(--muted);
}
.img-upload-preview {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.img-upload-preview img {
  width: 100%;
  max-height: 170px;
  object-fit: cover;
  border-radius: 12px;
  border: 1px solid var(--line);
  background: #f1f3f1;
}
.img-upload-actions {
  display: flex;
  gap: 14px;
}
.img-upload-actions button {
  border: 0;
  background: none;
  padding: 0;
  font-size: 12px;
  font-weight: 700;
  color: var(--green);
  cursor: pointer;
}
.img-upload-actions button.danger {
  color: var(--danger);
}
</style>

<!-- Gaya untuk tampilan hasil unggah di daftar Kajian dan kartu Jumat Berkah (sengaja global). -->
<style>
.event-thumb {
  width: 68px;
  height: 68px;
  flex: none;
  object-fit: cover;
  border-radius: 12px;
  border: 1px solid var(--line);
}
.campaign-banner {
  display: block;
  width: 100%;
  max-height: 220px;
  object-fit: cover;
  border-radius: 12px;
  margin-top: 14px;
  border: 1px solid var(--line);
}
</style>
