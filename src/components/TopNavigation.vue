<script setup lang="ts">
import { ref } from 'vue';
import UserAction, { type ButtonItem } from './UserAction.vue';


const env = window.__ENV__ || {}

const shoppingBagAction: ButtonItem = {
  type: "button",
  function: ()=>{},
  text: "",
  icon: ref("shopping_bag"),
  style: "link",
}
</script>

<template>
  <header style="min-height: 90px; display: flex; flex-direction: row; justify-content: space-between; align-items: center; background-color: white; color: black;">
    <section
      onclick="location.href='/'"
      class="title"
    >
      <span class="material-icons heading-title-icon"> attach_file </span>
      <a href="/"><h1 class="heading-title">Richmond Paper Supply</h1></a>
    </section>
    <nav>
      <ul style="display: flex; flex-direction: row; justify-content: center; align-items: center; color: black;">
        <li class="navigation-item"><a href="/">Home</a></li>
        <li class="navigation-item"><a href="/about-us">About</a></li>
        <li class="navigation-item"><a>Products</a></li>
        <li class="navigation-item"><a href="/sustainability">Sustainability</a></li>
        <li class="navigation-item"><a href="/custom-printed">Custom Printed</a></li>
        <li class="navigation-item"><a href="/product-category/seasonal-offers/end-of-line">Offers</a></li>
        <li class="navigation-item"><a href="/samples">Samples</a></li>
        <li class="navigation-item"><a href="/contact-us">Contact</a></li>
        <li class="navigation-item"><a href="/category/news">News</a></li>
        <li class="navigation-item"><UserAction action-location="center" :actions="[shoppingBagAction]"/></li>
      </ul>
    </nav>
  </header>
  <p v-if="env.ENVIRONMENT !== 'production' && env.ENVIRONMENT !== 'local'" style="background-color: yellow; color: black; text-align: center; font-weight: bold;">THIS IS A TESTING WEBSITE AND IS NOT INTENDED FOR PUBLIC USE - ORDERS WILL NOT BE FULFILLED</p>
</template>
