import { useToast } from '@/composables/useToast'

/** Aksi bersama untuk halaman detail kegiatan: bagikan tautan dan buka peta. */
export function useEventActions() {
  const { show } = useToast()

  async function shareLink(payload: { title: string; text: string }) {
    const shareData = { ...payload, url: window.location.href }

    try {
      if (navigator.share) {
        await navigator.share(shareData)
        return
      }

      await navigator.clipboard.writeText(shareData.url)
      show('Tautan berhasil disalin.', 'success')
    } catch (error) {
      // Pengguna menutup dialog bagikan: bukan kesalahan.
      if (error instanceof DOMException && error.name === 'AbortError') return

      show('Tautan gagal dibagikan. Silakan coba lagi.', 'warning')
    }
  }

  function openMaps(query: string) {
    window.open(
      `https://www.google.com/maps/search/?api=1&query=${encodeURIComponent(query)}`,
      '_blank',
      'noopener,noreferrer',
    )
  }

  return { shareLink, openMaps }
}
