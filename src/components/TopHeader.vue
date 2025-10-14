<script setup lang="ts">

const env = window.__ENV__ || {}
</script>

<template>
  <header style="min-height: 60px">
    <section
      onclick="location.href='/'"
      class="title"
    >
      <span class="material-icons heading-title"> attach_file </span>
      <a href="/"><h1 class="heading-title">Richmond Paper Supply</h1></a>
    </section>
  </header>
  <p v-if="env.ENVIRONMENT !== 'production'" style="background-color: yellow; color: black; text-align: center; font-weight: bold;">THIS IS A TESTING WEBSITE AND IS NOT INTENDED FOR PUBLIC USE - ORDERS WILL NOT BE FULFILLED</p>
</template>
