<script setup lang="ts">
import jsQR from 'jsqr'
import { computed, onBeforeUnmount, onDeactivated, onMounted, ref, watch } from 'vue'

import {
  events,
  jumatPrograms,
  scanCheckinToken,
  scanRedeemToken,
  tk,
} from '../tkStore'
import { fmtDate } from './format'
import TkBtn from './TkBtn.vue'
import TkIcon from './TkIcon.vue'

type ScanResult = {
  tone: 'success' | 'danger'
  title: string
  text: string
}

type CameraState = 'idle' | 'starting' | 'active' | 'error'

interface BarcodeDetectorLike {
  detect(source: ImageBitmapSource): Promise<Array<{ rawValue?: string }>>
}

interface BarcodeDetectorConstructor {
  new (options?: { formats?: string[] }): BarcodeDetectorLike
  getSupportedFormats?: () => Promise<string[]>
}

const SCAN_INTERVAL_MS = 120
const QR_COOLDOWN_MS = 2500

const mode = ref<'checkin' | 'redeem'>('checkin')
const token = ref('')
const busy = ref(false)
const currentResult = ref<ScanResult | null>(null)

const videoRef = ref<HTMLVideoElement | null>(null)
const cameraState = ref<CameraState>('idle')
const cameraError = ref<string | null>(null)
const facingMode = ref<'environment' | 'user'>('environment')

let mediaStream: MediaStream | null = null
let rafId: number | null = null
let lastFrameAt = 0
let lastScannedToken = ''
let lastScannedAt = 0
let detector: BarcodeDetectorLike | null = null
let canvas: HTMLCanvasElement | null = null
let canvasCtx: CanvasRenderingContext2D | null = null
let isUnmounted = false

const activeEvent = computed(() => events.find((e) => e.status === 'Terbit') ?? events[0])
const activeJumat = computed(
  () => jumatPrograms.find((p) => p.status === 'Berjalan') ?? jumatPrograms[0],
)

const bannerTitle = computed(() =>
  mode.value === 'checkin'
    ? (activeEvent.value?.title ?? 'Scanner Presensi Kajian')
    : (activeJumat.value?.title ?? 'Scanner Voucher Jumat Berkah'),
)

const bannerSub = computed(() => {
  if (mode.value === 'checkin') {
    return activeEvent.value
      ? `${fmtDate(activeEvent.value.dateISO)} · ${activeEvent.value.time.replace(':', '.')} WIB`
      : 'Belum ada kajian terbit'
  }
  return activeJumat.value
    ? `${fmtDate(activeJumat.value.dateISO)} · ${activeJumat.value.claimed}/${activeJumat.value.quota} porsi`
    : 'Belum ada program Jumat Berkah'
})

async function initBarcodeDetector(): Promise<BarcodeDetectorLike | null> {
  const win = window as Window & { BarcodeDetector?: BarcodeDetectorConstructor }
  const Detector = win.BarcodeDetector
  if (!Detector) return null
  try {
    if (typeof Detector.getSupportedFormats === 'function') {
      const formats = await Detector.getSupportedFormats()
      if (!formats.includes('qr_code')) return null
    }
    return new Detector({ formats: ['qr_code'] })
  } catch {
    return null
  }
}

function stopCamera(preserveError = false) {
  if (rafId !== null) {
    cancelAnimationFrame(rafId)
    rafId = null
  }
  if (mediaStream) {
    mediaStream.getTracks().forEach((track) => track.stop())
    mediaStream = null
  }
  if (videoRef.value) {
    videoRef.value.srcObject = null
  }
  if (!preserveError) {
    cameraState.value = 'idle'
    cameraError.value = null
  }
}

function mapCameraError(err: unknown): string {
  const name = err instanceof Error ? err.name : ''
  if (name === 'NotAllowedError' || name === 'PermissionDeniedError') {
    return 'Izin kamera ditolak. Izinkan akses kamera di browser atau gunakan input manual di bawah.'
  }
  if (name === 'NotFoundError' || name === 'DevicesNotFoundError' || name === 'OverconstrainedError') {
    return 'Kamera tidak ditemukan pada perangkat ini. Gunakan input manual di bawah.'
  }
  if (name === 'NotReadableError' || name === 'TrackStartError') {
    return 'Kamera sedang digunakan oleh aplikasi lain.'
  }
  return 'Gagal mengaktifkan kamera. Gunakan input manual di bawah.'
}

async function decodeFrame(video: HTMLVideoElement): Promise<string | null> {
  if (detector) {
    try {
      const codes = await detector.detect(video)
      const first = codes.find((c) => c.rawValue && c.rawValue.trim())
      if (first?.rawValue) return first.rawValue.trim()
    } catch {
      detector = null
    }
  }

  const width = video.videoWidth
  const height = video.videoHeight
  if (!width || !height) return null

  if (!canvas) {
    canvas = document.createElement('canvas')
    canvasCtx = canvas.getContext('2d', { willReadFrequently: true })
  }
  if (!canvas || !canvasCtx) return null

  if (canvas.width !== width || canvas.height !== height) {
    canvas.width = width
    canvas.height = height
  }

  canvasCtx.drawImage(video, 0, 0, width, height)
  const imageData = canvasCtx.getImageData(0, 0, width, height)
  const code = jsQR(imageData.data, width, height, { inversionAttempts: 'dontInvert' })
  return code?.data?.trim() || null
}

function handleDetectedToken(rawValue: string) {
  const now = Date.now()
  if (busy.value || tk.offline) return
  if (rawValue === lastScannedToken && now - lastScannedAt < QR_COOLDOWN_MS) return

  lastScannedToken = rawValue
  lastScannedAt = now
  token.value = rawValue
  void submitScan()
}

function scheduleNextFrame() {
  if (cameraState.value !== 'active' || isUnmounted) return
  rafId = requestAnimationFrame((ts) => {
    void scanTick(ts)
  })
}

async function scanTick(timestamp: number) {
  if (cameraState.value !== 'active' || isUnmounted) return

  const video = videoRef.value
  if (
    video &&
    video.readyState >= HTMLMediaElement.HAVE_ENOUGH_DATA &&
    timestamp - lastFrameAt >= SCAN_INTERVAL_MS
  ) {
    lastFrameAt = timestamp
    if (!busy.value && !tk.offline) {
      const detected = await decodeFrame(video)
      if (detected) {
        handleDetectedToken(detected)
      }
    }
  }

  scheduleNextFrame()
}

async function startCamera() {
  if (tk.offline || cameraState.value === 'starting') return

  stopCamera()

  if (!navigator.mediaDevices?.getUserMedia) {
    cameraState.value = 'error'
    cameraError.value = 'Browser tidak mendukung akses kamera. Gunakan input manual di bawah.'
    return
  }

  cameraState.value = 'starting'
  cameraError.value = null

  try {
    const stream = await navigator.mediaDevices.getUserMedia({
      video: {
        facingMode: { ideal: facingMode.value },
        width: { ideal: 1280 },
        height: { ideal: 720 },
      },
      audio: false,
    })

    if (isUnmounted) {
      stream.getTracks().forEach((track) => track.stop())
      return
    }

    mediaStream = stream
    const video = videoRef.value
    if (video) {
      video.srcObject = stream
      await video.play()
    }

    if (!detector) {
      detector = await initBarcodeDetector()
    }

    cameraState.value = 'active'
    lastFrameAt = 0
    scheduleNextFrame()
  } catch (err) {
    stopCamera(true)
    cameraState.value = 'error'
    cameraError.value = mapCameraError(err)
  }
}

function toggleFacingMode() {
  facingMode.value = facingMode.value === 'environment' ? 'user' : 'environment'
  if (cameraState.value === 'active' || cameraState.value === 'error') {
    void startCamera()
  }
}

async function submitScan() {
  const value = token.value.trim()
  if (!value || tk.offline || busy.value) return
  busy.value = true
  currentResult.value = null

  const res =
    mode.value === 'checkin' ? await scanCheckinToken(value) : await scanRedeemToken(value)
  busy.value = false

  if (res.ok) {
    currentResult.value = {
      tone: 'success',
      title: `Sah: ${res.data.user_name || 'Jamaah'}`,
      text: res.data.message || 'Berhasil dipindai.',
    }
    token.value = ''
  } else {
    currentResult.value = {
      tone: 'danger',
      title: 'Gagal memindai QR',
      text: res.message || 'QR tidak valid atau sudah digunakan.',
    }
  }
}

watch(
  () => tk.offline,
  (offline) => {
    if (offline) {
      stopCamera()
    }
  },
)

onMounted(() => {
  isUnmounted = false
  if (!tk.offline) {
    void startCamera()
  }
})

onDeactivated(() => {
  stopCamera()
})

onBeforeUnmount(() => {
  isUnmounted = true
  stopCamera()
})
</script>

<template>
  <div class="scanner">
    <div class="scanner-bg" />

    <div class="scan-stage">
      <div class="state-tabs">
        <button :class="{ active: mode === 'checkin' }" @click="mode = 'checkin'">
          Tiket Kajian
        </button>
        <button :class="{ active: mode === 'redeem' }" @click="mode = 'redeem'">
          Jumat Berkah
        </button>
      </div>

      <div class="scan-frame">
        <video
          v-show="cameraState === 'active'"
          ref="videoRef"
          class="scan-video"
          autoplay
          playsinline
          muted
        />
        <i /><i /><i /><i />
        <div :class="['scan-frame-body', { 'is-live': cameraState === 'active' }]">
          <div class="scan-event">
            <span>{{ bannerTitle }}</span>
            <b>{{ bannerSub }}</b>
          </div>

          <template v-if="cameraState === 'active'">
            <span class="scan-live-hint">
              {{ busy ? 'Memverifikasi QR...' : 'Arahkan kamera ke QR Code jamaah' }}
            </span>
          </template>
          <template v-else>
            <TkIcon :name="cameraState === 'error' ? 'alert' : 'qr'" :size="42" />
            <span v-if="tk.offline">Scan nonaktif saat offline</span>
            <span v-else-if="cameraState === 'starting'">Mengaktifkan kamera...</span>
            <span v-else-if="cameraState === 'error' && cameraError" class="scan-cam-error">
              {{ cameraError }}
            </span>
            <span v-else>Aktifkan kamera atau masukkan token QR jamaah</span>
          </template>
        </div>
      </div>

      <div class="scan-controls">
        <button
          v-if="cameraState !== 'active'"
          type="button"
          class="scan-ctrl-btn primary"
          :disabled="tk.offline || cameraState === 'starting'"
          @click="startCamera"
        >
          <TkIcon name="camera" :size="15" />
          <span>{{ cameraState === 'starting' ? 'Memuat...' : 'Aktifkan Kamera' }}</span>
        </button>
        <template v-else>
          <button
            type="button"
            class="scan-ctrl-btn"
            :disabled="tk.offline"
            @click="toggleFacingMode"
          >
            <TkIcon name="camera" :size="15" />
            <span>
              Ganti Kamera ({{ facingMode === 'environment' ? 'Belakang' : 'Depan' }})
            </span>
          </button>
          <button type="button" class="scan-ctrl-btn" @click="stopCamera()">
            <TkIcon name="x" :size="15" />
            <span>Matikan</span>
          </button>
        </template>
      </div>

      <form class="scan-form" @submit.prevent="submitScan">
        <input
          v-model="token"
          type="text"
          :disabled="tk.offline || busy"
          placeholder="Tempel token QR dinamis jamaah..."
          aria-label="Token QR"
        />
        <TkBtn type="submit" icon="scan" :disabled="tk.offline || busy || !token.trim()">
          {{ busy ? 'Memproses...' : 'Verifikasi' }}
        </TkBtn>
      </form>
    </div>

    <div
      v-if="currentResult"
      :class="['result-sheet', currentResult.tone]"
      role="status"
      aria-live="assertive"
    >
      <div class="result-icon">
        <TkIcon :name="currentResult.tone === 'danger' ? 'x' : 'check'" :size="30" />
      </div>
      <div>
        <span>HASIL PEMINDAIAN</span>
        <h2>{{ currentResult.title }}</h2>
        <p>{{ currentResult.text }}</p>
      </div>
      <button aria-label="Tutup hasil" @click="currentResult = null"><TkIcon name="x" /></button>
    </div>
  </div>
</template>
