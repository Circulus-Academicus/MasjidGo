import { onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import { useRoute } from 'vue-router'

/**
 * Satu menu dropdown terbuka pada satu waktu. Menutup otomatis saat klik di luar
 * `containerRef`, menekan Escape, atau berpindah halaman.
 */
export function useDropdownMenu<T extends string>() {
  const route = useRoute()

  const containerRef = ref<HTMLElement | null>(null)
  const openMenu = shallowRef<T | null>(null)

  function toggle(name: T) {
    openMenu.value = openMenu.value === name ? null : name
  }

  function close() {
    openMenu.value = null
  }

  function handleDocumentClick(event: MouseEvent) {
    if (!openMenu.value) return
    if (event.target instanceof Node && containerRef.value?.contains(event.target)) return

    close()
  }

  function handleKeydown(event: KeyboardEvent) {
    if (event.key === 'Escape') close()
  }

  onMounted(() => {
    document.addEventListener('click', handleDocumentClick)
    document.addEventListener('keydown', handleKeydown)
  })

  onBeforeUnmount(() => {
    document.removeEventListener('click', handleDocumentClick)
    document.removeEventListener('keydown', handleKeydown)
  })

  watch(() => route.fullPath, close)

  return { containerRef, openMenu, toggle, close }
}
