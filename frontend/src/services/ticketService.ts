import { ticketSeeds } from '@/mocks/tickets'
import { simulateRequest } from '@/services/shared'

/** Tiket milik jamaah. SAAT INI dari data dummy; ganti dengan `fetch` ke API. */
export function fetchTicketSeeds() {
  return simulateRequest(() => [...ticketSeeds])
}
