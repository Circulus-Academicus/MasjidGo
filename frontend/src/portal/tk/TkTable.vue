<script setup lang="ts">
import TkPill from './TkPill.vue'
const props = defineProps<{ kind: 'participants' | 'committee' }>()
const participants = [
  ['Ahmad Fauzan', '0812 3456 7812', 'Hadir'],
  ['Nur Aisyah', '0813 9876 2451', 'Terdaftar'],
  ['Fajar Hidayat', '0857 1267 9088', 'Hadir'],
]
const committee = [
  ['Arif Rahman', 'Owner', '0812 3344 5566'],
  ['Budi Santoso', 'Bendahara', '0813 7788 9900'],
  ['Siti Nurhayati', 'Panitia', '0856 1122 3344'],
]
const data = props.kind === 'participants' ? participants : committee
</script>
<template>
  <div class="desktop-table">
    <table>
      <thead>
        <tr>
          <th>Nama</th>
          <th>{{ kind === 'participants' ? 'Nomor HP' : 'Peran' }}</th>
          <th>{{ kind === 'participants' ? 'Kehadiran' : 'Nomor HP' }}</th>
          <th>Aksi</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="r in data" :key="r[0]">
          <td v-for="(v, i) in r" :key="i">
            <TkPill
              v-if="kind === 'participants' && i === 2"
              :tone="v === 'Hadir' ? 'green' : 'gray'"
              :icon="v === 'Hadir' ? 'check' : 'clock'"
              >{{ v }}</TkPill
            >
            <template v-else>{{ v }}</template>
          </td>
          <td><button class="text-button">Lihat</button></td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
