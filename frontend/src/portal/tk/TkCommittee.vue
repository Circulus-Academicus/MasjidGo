<script setup lang="ts">
import TkCard from './TkCard.vue'
import TkBtn from './TkBtn.vue'
import TkTable from './TkTable.vue'
import TkPageTitle from './TkPageTitle.vue'
</script>
<template>
  <TkPageTitle title="Panitia" subtitle="Kelola akses pengurus dan panitia masjid."
    ><TkBtn icon="plus">Undang anggota</TkBtn></TkPageTitle
  >
  <TkCard class="table-card">
    <div class="table-title">
      <div>
        <h2>Anggota aktif</h2>
        <p>3 anggota pengurus dan panitia</p>
      </div>
    </div>
    <TkTable kind="committee" />
  </TkCard>
</template>
