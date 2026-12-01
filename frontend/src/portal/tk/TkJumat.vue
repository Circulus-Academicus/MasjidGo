<script setup lang="ts">
import TkIcon from './TkIcon.vue'
import TkCard from './TkCard.vue'
import TkBtn from './TkBtn.vue'
import TkPill from './TkPill.vue'
import TkProgress from './TkProgress.vue'
import TkPageTitle from './TkPageTitle.vue'
</script>
<template>
  <TkPageTitle
    title="Jumat Berkah"
    subtitle="Kelola pembagian konsumsi Jumat secara terpisah dari kegiatan kajian."
  >
    <TkBtn icon="plus">Buat kegiatan</TkBtn>
  </TkPageTitle>
  <div class="cash-summary friday-summary">
    <TkCard
      ><span>Porsi disiapkan</span>
      <h2>250 porsi</h2>
      <p>Jumat, 23 Mei 2025</p></TkCard
    >
    <TkCard
      ><span>Sudah dibagikan</span>
      <h2 class="positive">186 porsi</h2>
      <p>74% tersalurkan</p></TkCard
    >
    <TkCard
      ><span>Sisa tersedia</span>
      <h2>64 porsi</h2>
      <p>Pemindaian masih dibuka</p></TkCard
    >
  </div>
  <TkCard class="campaign">
    <div class="campaign-head">
      <div class="icon-round"><TkIcon name="utensils" /></div>
      <TkPill tone="green" icon="check">Berjalan</TkPill>
    </div>
    <span>JUMAT BERKAH</span>
    <h2>Pembagian Nasi Jumat</h2>
    <p>Dapur Berkah Solo · Klaim dibuka pukul 11.30–13.30 WIB.</p>
    <div class="amount-row"><b>186 dari 250 porsi</b><span>74%</span></div>
    <TkProgress :value="74" />
    <div class="campaign-foot">
      <span>Gunakan Scanner Lapangan untuk mencatat pengambilan.</span>
    </div>
  </TkCard>
</template>
