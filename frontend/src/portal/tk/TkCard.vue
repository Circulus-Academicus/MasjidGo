<template>
  <section :class="['card', { clickable: !!$attrs.onClick }]"><slot /></section>
</template>
