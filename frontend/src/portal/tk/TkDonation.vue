<script setup lang="ts">
import TkIcon from './TkIcon.vue'
import TkCard from './TkCard.vue'
import TkBtn from './TkBtn.vue'
import TkPill from './TkPill.vue'
import TkProgress from './TkProgress.vue'
import TkLocked from './TkLocked.vue'
import TkPageTitle from './TkPageTitle.vue'
</script>
<template>
  <TkPageTitle title="Kampanye Donasi" subtitle="Galang dukungan jamaah untuk kebutuhan masjid."
    ><TkBtn icon="plus">Buat kampanye</TkBtn></TkPageTitle
  >
  <TkCard class="campaign">
    <div class="campaign-head">
      <div class="icon-round"><TkIcon name="heart" /></div>
      <TkPill tone="green" icon="check">Aktif</TkPill>
    </div>
    <span>PEMBANGUNAN</span>
    <h2>Renovasi Tempat Wudhu Ramah Lansia</h2>
    <p>Mendukung akses yang aman dan nyaman untuk seluruh jamaah.</p>
    <div class="amount-row"><b>Rp 32.500.000</b><span>dari Rp 50.000.000</span></div>
    <TkProgress :value="65" />
    <div class="campaign-foot">
      <span>65% terkumpul · 124 donatur</span><TkBtn variant="outline">Tutup kampanye</TkBtn>
    </div>
  </TkCard>
  <TkLocked text="Fitur donasi aktif setelah masjid terverifikasi." cta="Lihat status KYC" />
</template>
