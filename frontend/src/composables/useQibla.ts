import { computed, onMounted, onUnmounted, ref } from 'vue'

import { useToast } from '@/composables/useToast'
import {
    calculateKaabahDistanceKm,
    calculateQiblaBearing,
    DEFAULT_CITY,
    headingFromOrientation,
    type CityPreset,
} from '@/utils/qibla'

type OrientationPermissionCapable = typeof DeviceOrientationEvent & {
    requestPermission?: () => Promise<'granted' | 'denied'>
}

/** Lokasi acuan, arah kiblat, dan sensor kompas perangkat. */
export function useQibla() {
    const { show } = useToast()

    const activeCityId = ref<string | null>(DEFAULT_CITY.id)
    const coords = ref({ lat: DEFAULT_CITY.lat, lng: DEFAULT_CITY.lng })
    const locationLabel = ref(DEFAULT_CITY.name)
    const isLocating = ref(false)
    const heading = ref<number | null>(null)

    const bearing = computed(() => calculateQiblaBearing(coords.value.lat, coords.value.lng))
    const distanceKm = computed(() =>
        calculateKaabahDistanceKm(coords.value.lat, coords.value.lng),
    )

    function selectCity(city: CityPreset) {
        activeCityId.value = city.id
        coords.value = { lat: city.lat, lng: city.lng }
        locationLabel.value = city.name
    }

    function locateMe() {
        if (!navigator.geolocation) {
            show('Browser tidak mendukung geolokasi, pilih kota manual.', 'info')
            return
        }

        isLocating.value = true
        navigator.geolocation.getCurrentPosition(
            (pos) => {
                activeCityId.value = null
                coords.value = { lat: pos.coords.latitude, lng: pos.coords.longitude }
                locationLabel.value = `${pos.coords.latitude.toFixed(2)}°, ${pos.coords.longitude.toFixed(2)}°`
                isLocating.value = false
                show('Lokasi diperbarui dari GPS.', 'success')
            },
            () => {
                isLocating.value = false
                show('Izin lokasi tidak aktif, tetap pakai lokasi terpilih.', 'info')
            },
            { enableHighAccuracy: true, timeout: 8000 },
        )
    }

    async function enableCompassSensor() {
        // Browser lama tidak punya DeviceOrientationEvent sama sekali.
        const DeviceOrientation =
            typeof DeviceOrientationEvent === 'undefined'
                ? undefined
                : (DeviceOrientationEvent as OrientationPermissionCapable)

        if (typeof DeviceOrientation?.requestPermission === 'function') {
            try {
                const permission = await DeviceOrientation.requestPermission()

                if (permission !== 'granted') {
                    show('Izin sensor kompas ditolak, tetap pakai mode sudut tetap.', 'info')
                    return
                }

                show('Sensor kompas diaktifkan.', 'success')
            } catch {
                show('Tidak bisa meminta izin sensor di perangkat ini.', 'info')
            }

            return
        }

        show(
            heading.value !== null
                ? 'Sensor kompas sudah aktif.'
                : 'Putar perangkat atau cek dukungan sensor orientasi browser.',
            'info',
        )
    }

    function handleOrientation(event: DeviceOrientationEvent) {
        const next = headingFromOrientation({
            webkitCompassHeading: (event as DeviceOrientationEvent & { webkitCompassHeading?: number })
                .webkitCompassHeading,
            absolute: event.absolute,
            alpha: event.alpha,
        })

        if (next !== null) heading.value = next
    }

    onMounted(() => {
        window.addEventListener('deviceorientationabsolute', handleOrientation, true)
        window.addEventListener('deviceorientation', handleOrientation, true)
    })

    onUnmounted(() => {
        window.removeEventListener('deviceorientationabsolute', handleOrientation, true)
        window.removeEventListener('deviceorientation', handleOrientation, true)
    })

    return {
        activeCityId,
        locationLabel,
        isLocating,
        heading,
        bearing,
        distanceKm,
        selectCity,
        locateMe,
        enableCompassSensor,
    }
}
