import { ref } from 'vue'
import { defineStore } from 'pinia'

import { useLoadState } from '@/composables/useLoadState'
import { fetchDonations } from '@/services/donationService'
import type { Donation, EntityId } from '@/types/jamaah'

/** Program donasi. Panggil `ensureLoaded()` di halaman yang membutuhkannya. */
export const useDonationStore = defineStore('donations', () => {
  const list = ref<Donation[]>([])

  const { status, error, run, ensure } = useLoadState()

  function apply(data: Donation[]) {
    list.value = data
  }

  const load = () => run(fetchDonations, apply)
  const ensureLoaded = () => ensure(fetchDonations, apply)

  function getById(id: EntityId) {
    return list.value.find((donation) => String(donation.id) === String(id))
  }

  return { status, error, load, ensureLoaded, list, getById }
})
