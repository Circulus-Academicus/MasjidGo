import { computed, ref } from 'vue'
import { defineStore } from 'pinia'

import { useLoadState } from '@/composables/useLoadState'
import {
  claimVoucher,
  createEventRegistration,
  fetchTicketSeeds,
} from '@/services/ticketService'
import { fail, ok, type ServiceResult } from '@/services/shared'
import { useEventStore } from '@/stores/events'
import type { EntityId, Ticket, TicketCategory, TicketSeed } from '@/types/jamaah'
import { buildTicket } from '@/utils/event'

/**
 * Tiket milik jamaah dari backend: pendaftaran kegiatan (`/me/tickets`) dan
 * klaim kupon (`/me/vouchers`). Aksi daftar/klaim memanggil API lalu memuat
 * ulang daftar agar tiket dan kuota kegiatan tetap sinkron.
 */
export const useTicketStore = defineStore('tickets', () => {
  const events = useEventStore()

  const records = ref<TicketSeed[]>([])

  const { status, error, run, ensure } = useLoadState()

  function apply(data: TicketSeed[]) {
    records.value = data
  }

  const load = () => run(fetchTicketSeeds, apply)
  const ensureLoaded = () => ensure(fetchTicketSeeds, apply)

  const tickets = computed<Ticket[]>(() => {
    const now = new Date()

    return records.value.map((record) => buildTicket(record, now))
  })

  const activeCount = computed(
    () => tickets.value.filter((ticket) => ticket.status === 'Akan Datang').length,
  )

  function getById(id: EntityId) {
    return tickets.value.find((ticket) => String(ticket.id) === String(id))
  }

  /** Tiket aktif untuk kegiatan/kupon tertentu; mencegah daftar atau klaim ganda. */
  function findFor(category: TicketCategory, id: EntityId) {
    return tickets.value.find(
      (ticket) =>
        ticket.category === category &&
        (category === 'Jumat Berkah'
          ? String(ticket.campaignId) === String(id)
          : String(ticket.eventId) === String(id)) &&
        ticket.status !== 'Dibatalkan',
    )
  }

  async function registerKajian(kajianId: EntityId): Promise<ServiceResult<Ticket>> {
    const kajian = events.getKajianById(kajianId)

    if (!kajian) return fail('Kajian tidak ditemukan.')
    if (findFor('Kajian', kajianId)) return fail('Kamu sudah terdaftar di kajian ini.')

    const created = await createEventRegistration(String(kajianId))
    if (!created.ok) return created

    await Promise.all([load(), events.load()])

    const ticket = findFor('Kajian', kajianId)
    if (!ticket) {
      return fail('Pendaftaran tercatat, tetapi tiket belum tampil. Muat ulang halaman tiket.')
    }

    return ok(ticket)
  }

  async function claimJumatBerkah(
    campaignId: EntityId,
  ): Promise<ServiceResult<Ticket>> {
    const item = events.getJumatBerkahById(campaignId)

    if (!item) return fail('Jumat Berkah tidak ditemukan.')
    if (findFor('Jumat Berkah', campaignId)) return fail('Kamu sudah mengambil kupon ini.')

    const claim = await claimVoucher(String(campaignId))
    if (!claim.ok) return claim

    await Promise.all([load(), events.load()])

    const ticket = findFor('Jumat Berkah', campaignId)
    if (!ticket) {
      return fail('Kupon tercatat, tetapi tiket belum tampil. Muat ulang halaman tiket.')
    }

    return ok(ticket)
  }

  return {
    status,
    error,
    load,
    ensureLoaded,
    tickets,
    activeCount,
    getById,
    findFor,
    registerKajian,
    claimJumatBerkah,
  }
})
