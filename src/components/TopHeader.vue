<script setup lang="ts">

const env = window.__ENV__ || {}
</script>

<template>
  <header style="min-height: 60px">
    <section
      onclick="location.href='/'"
      class=""
      style="display: flex; gap: 5px; margin-left: 15px"
    >
      <span class="material-icons heading"> attach_file </span>
      <a href="/" class="heading">Richmond Paper Supply</a>
    </section>
  </header>
  <p v-if="env.ENVIRONMENT !== 'production'" style="background-color: yellow; color: black; text-align: center; font-weight: bold;">THIS IS A TESTING WEBSITE AND IS NOT INTENDED FOR PUBLIC USE - ORDERS WILL NOT BE FULFILLED</p>
</template>
