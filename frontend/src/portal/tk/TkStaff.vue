<script setup lang="ts">
import TkIcon from './TkIcon.vue'
import TkCard from './TkCard.vue'
import TkBtn from './TkBtn.vue'
import TkPill from './TkPill.vue'
import TkPageTitle from './TkPageTitle.vue'

const days = [
  ['Jumat, 23 Mei', 'Ustadz Ahmad Zaini', 'KH. Miftah Faqih', 'Rizky Maulana'],
  ['Jumat, 30 Mei', 'Ustadz M. Ridwan', 'Slot kosong', 'Fajar Hidayat'],
]
const roles = ['Imam', 'Khotib', 'Muazin']
</script>
<template>
  <TkPageTitle title="Petugas Sholat" subtitle="Roster mingguan dan pengingat petugas via WhatsApp."
    ><TkBtn icon="plus">Isi jadwal</TkBtn></TkPageTitle
  >
  <div class="roster">
    <TkCard v-for="d in days" :key="d[0]">
      <div class="roster-date">
        <TkIcon name="calendar" /><b>{{ d[0] }}</b
        ><TkPill tone="green" icon="send">Pengingat H-1</TkPill>
      </div>
      <div
        v-for="(r, i) in roles"
        :key="r"
        :class="['roster-slot', { empty: d[i + 1] === 'Slot kosong' }]"
      >
        <span>{{ r }}</span
        ><b>{{ d[i + 1] }}</b>
        <button v-if="d[i + 1] === 'Slot kosong'">Isi slot</button>
        <TkPill v-else :tone="i === 0 ? 'green' : 'orange'" :icon="i === 0 ? 'check' : 'clock'">{{
          i === 0 ? 'Terkirim' : 'Menunggu'
        }}</TkPill>
      </div>
    </TkCard>
  </div>
  <div class="section-heading">
    <div>
      <h2>Kotak masuk tukar jadwal</h2>
      <p>1 permintaan menunggu keputusan</p>
    </div>
  </div>
  <TkCard class="swap-card">
    <div class="avatar">FM</div>
    <div>
      <b>Fajar Hidayat</b>
      <p>Meminta tukar jadwal muazin 30 Mei dengan 6 Juni.</p>
    </div>
    <div class="button-row"><TkBtn variant="danger">Tolak</TkBtn><TkBtn>Setujui</TkBtn></div>
  </TkCard>
</template>
