<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import L from 'leaflet'
import 'leaflet/dist/leaflet.css'
import markerIcon2x from 'leaflet/dist/images/marker-icon-2x.png'
import markerIcon from 'leaflet/dist/images/marker-icon.png'
import markerShadow from 'leaflet/dist/images/marker-shadow.png'

const props = withDefaults(
  defineProps<{
    lat: number
    lng: number
    zoom?: number
    heightClass?: string
    disabled?: boolean
  }>(),
  {
    zoom: 16,
    heightClass: 'h-64 sm:h-72',
    disabled: false,
  },
)

const emit = defineEmits<{
  'update:lat': [value: number]
  'update:lng': [value: number]
}>()

// Pastikan ikon marker Leaflet tetap terbaca di build produksi Vite/Vercel.
delete (L.Icon.Default.prototype as unknown as Record<string, unknown>)._getIconUrl
L.Icon.Default.mergeOptions({
  iconRetinaUrl: markerIcon2x,
  iconUrl: markerIcon,
  shadowUrl: markerShadow,
})

const pinIcon = L.icon({
  iconUrl: markerIcon,
  iconRetinaUrl: markerIcon2x,
  shadowUrl: markerShadow,
  iconSize: [25, 41],
  iconAnchor: [12, 41],
  popupAnchor: [1, -34],
  shadowSize: [41, 41],
})

const mapContainer = ref<HTMLElement | null>(null)
const latInput = ref(formatCoord(props.lat))
const lngInput = ref(formatCoord(props.lng))

let map: L.Map | null = null
let marker: L.Marker | null = null
let resizeObserver: ResizeObserver | null = null

function formatCoord(value: number): string {
  return Number.isFinite(value) ? value.toFixed(6) : ''
}

function roundCoord(value: number): number {
  return Math.round(value * 1_000_000) / 1_000_000
}

function isValidLatLng(lat: number, lng: number): boolean {
  return (
    Number.isFinite(lat) &&
    Number.isFinite(lng) &&
    lat >= -90 &&
    lat <= 90 &&
    lng >= -180 &&
    lng <= 180
  )
}

function updateCoordinates(lat: number, lng: number, panMap = false) {
  if (!isValidLatLng(lat, lng)) return

  const nextLat = roundCoord(lat)
  const nextLng = roundCoord(lng)

  latInput.value = formatCoord(nextLat)
  lngInput.value = formatCoord(nextLng)

  emit('update:lat', nextLat)
  emit('update:lng', nextLng)

  if (marker) {
    marker.setLatLng([nextLat, nextLng])
  }
  if (panMap && map) {
    map.panTo([nextLat, nextLng], { animate: true })
  }
}

function handleManualLatInput(event: Event) {
  const raw = (event.target as HTMLInputElement).value
  latInput.value = raw
  const parsed = Number.parseFloat(raw)
  if (Number.isFinite(parsed) && parsed >= -90 && parsed <= 90) {
    updateCoordinates(parsed, props.lng, true)
  }
}

function handleManualLngInput(event: Event) {
  const raw = (event.target as HTMLInputElement).value
  lngInput.value = raw
  const parsed = Number.parseFloat(raw)
  if (Number.isFinite(parsed) && parsed >= -180 && parsed <= 180) {
    updateCoordinates(props.lat, parsed, true)
  }
}

function normalizeInputsOnBlur() {
  latInput.value = formatCoord(props.lat)
  lngInput.value = formatCoord(props.lng)
}

watch(
  () => [props.lat, props.lng] as const,
  ([newLat, newLng]) => {
    if (!isValidLatLng(newLat, newLng)) return

    const currentLatNum = Number.parseFloat(latInput.value)
    const currentLngNum = Number.parseFloat(lngInput.value)
    if (
      !Number.isFinite(currentLatNum) ||
      Math.abs(currentLatNum - newLat) > 1e-6
    ) {
      latInput.value = formatCoord(newLat)
    }
    if (
      !Number.isFinite(currentLngNum) ||
      Math.abs(currentLngNum - newLng) > 1e-6
    ) {
      lngInput.value = formatCoord(newLng)
    }

    if (marker && map) {
      const current = marker.getLatLng()
      if (Math.abs(current.lat - newLat) > 1e-6 || Math.abs(current.lng - newLng) > 1e-6) {
        marker.setLatLng([newLat, newLng])
        map.panTo([newLat, newLng], { animate: true })
      }
    }
  },
)

onMounted(() => {
  if (!mapContainer.value) return

  const startLat = isValidLatLng(props.lat, props.lng) ? props.lat : -6.2088
  const startLng = isValidLatLng(props.lat, props.lng) ? props.lng : 106.8456

  map = L.map(mapContainer.value, {
    center: [startLat, startLng],
    zoom: props.zoom,
    scrollWheelZoom: true,
  })

  L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
    attribution: '&copy; OpenStreetMap',
    maxZoom: 19,
  }).addTo(map)

  marker = L.marker([startLat, startLng], {
    draggable: !props.disabled,
    icon: pinIcon,
  }).addTo(map)

  marker.on('dragend', () => {
    if (!marker || props.disabled) return
    const pos = marker.getLatLng()
    updateCoordinates(pos.lat, pos.lng, false)
  })

  map.on('click', (event: L.LeafletMouseEvent) => {
    if (props.disabled) return
    updateCoordinates(event.latlng.lat, event.latlng.lng, true)
  })

  if (typeof ResizeObserver !== 'undefined') {
    resizeObserver = new ResizeObserver(() => {
      map?.invalidateSize()
    })
    resizeObserver.observe(mapContainer.value)
  }

  setTimeout(() => {
    map?.invalidateSize()
  }, 150)
})

onBeforeUnmount(() => {
  resizeObserver?.disconnect()
  resizeObserver = null
  if (map) {
    map.remove()
    map = null
    marker = null
  }
})
</script>

<template>
  <div class="space-y-3">
    <div
      class="relative z-0 isolate overflow-hidden rounded-xl border border-border bg-surface-muted"
    >
      <div
        ref="mapContainer"
        :class="['w-full', heightClass]"
        role="application"
        aria-label="Peta penentu titik koordinat masjid"
      />
    </div>

    <div class="grid gap-3 sm:grid-cols-2">
      <div>
        <label class="field-label" for="pin-lat">Latitude</label>
        <input
          id="pin-lat"
          :value="latInput"
          type="number"
          step="0.000001"
          min="-90"
          max="90"
          inputmode="decimal"
          :disabled="disabled"
          class="input tabular-nums"
          placeholder="-6.208800"
          @input="handleManualLatInput"
          @blur="normalizeInputsOnBlur"
        />
      </div>

      <div>
        <label class="field-label" for="pin-lng">Longitude</label>
        <input
          id="pin-lng"
          :value="lngInput"
          type="number"
          step="0.000001"
          min="-180"
          max="180"
          inputmode="decimal"
          :disabled="disabled"
          class="input tabular-nums"
          placeholder="106.845600"
          @input="handleManualLngInput"
          @blur="normalizeInputsOnBlur"
        />
      </div>
    </div>

    <p class="text-[11px] leading-relaxed text-text-muted">
      Klik titik lokasi bangunan masjid pada peta atau geser pin penanda secara manual. Nilai
      Latitude &amp; Longitude tersinkronisasi otomatis dengan posisi pin.
    </p>
  </div>
</template>
