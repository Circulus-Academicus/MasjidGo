import { computed, ref } from 'vue'
import { defineStore } from 'pinia'

import { useLoadState } from '@/composables/useLoadState'
import { claimVoucherRequest, rsvpEventRequest } from '@/services/eventService'
import { fetchTicketSeeds } from '@/services/ticketService'
import { useEventStore } from '@/stores/events'
import type { EntityId, Ticket, TicketCategory, TicketSeed } from '@/types/jamaah'
import { buildTicket, makeBookingCode } from '@/utils/event'

type Attendee = { name: string; email?: string }

/**
 * Tiket milik jamaah. Mendaftar kajian atau mengambil kupon Jumat Berkah
 * membuat tiket baru dan menambah jumlah peserta di store kegiatan.
 * Dimuat lewat `ticketService`; panggil `ensureLoaded()` di halaman yang membutuhkannya.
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

  /** Tiket aktif untuk kegiatan tertentu; dipakai untuk mencegah daftar ganda. */
  function findFor(category: TicketCategory, eventId: EntityId) {
    return tickets.value.find(
      (ticket) =>
        ticket.category === category &&
        String(ticket.eventId) === String(eventId) &&
        ticket.status !== 'Dibatalkan',
    )
  }

  function nextId() {
    return records.value.reduce((max, record) => Math.max(max, Number(record.id) || 0), 0) + 1
  }

  async function registerKajian(kajianId: EntityId, attendee: Attendee): Promise<Ticket | null> {
    const kajian = events.getKajianById(kajianId)

    if (!kajian || kajian.status !== 'Pendaftaran Dibuka') return null
    if (findFor('Kajian', kajianId)) return null

    const res = await rsvpEventRequest(kajianId)
    if (!res.ok) return null

    const id = res.data.id || nextId()
    const record: TicketSeed = {
      id,
      title: kajian.title,
      subtitle: kajian.category,
      mosque: kajian.mosque,
      dateISO: kajian.dateISO,
      time: kajian.time,
      bookingCode: makeBookingCode('KJ', kajian.dateISO, Number(id) || 1),
      category: 'Kajian',
      eventId: kajian.id,
      location: `${kajian.location}, ${kajian.city}`,
      description: `${kajian.summary} Pemateri: ${kajian.speaker}.`,
      attendee,
    }

    records.value.unshift(record)
    events.markJoined('Kajian', kajian.id)

    return buildTicket(record)
  }

  async function claimJumatBerkah(
    jumatBerkahId: EntityId,
    attendee: Attendee,
  ): Promise<Ticket | null> {
    const item = events.getJumatBerkahById(jumatBerkahId)

    if (!item || item.status !== 'Kupon Tersedia') return null
    if (findFor('Jumat Berkah', jumatBerkahId)) return null

    const res = await claimVoucherRequest(jumatBerkahId)
    if (!res.ok) return null

    const id = res.data.claim_id || nextId()
    const record: TicketSeed = {
      id,
      title: item.title,
      subtitle: 'Sedekah Makanan Jamaah',
      mosque: item.mosque,
      dateISO: item.dateISO,
      time: item.time,
      bookingCode: makeBookingCode('JB', item.dateISO, Number(id) || 1),
      category: 'Jumat Berkah',
      eventId: item.id,
      location: `${item.location}, ${item.city}`,
      description: `Kupon pengambilan ${item.menu.toLowerCase()} dalam kegiatan Jumat Berkah.`,
      attendee,
    }

    records.value.unshift(record)
    events.markJoined('Jumat Berkah', item.id)

    return buildTicket(record)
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
