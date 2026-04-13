<script setup lang="ts">
import { computed, ref } from 'vue'
import FooterCard from './components/FooterCard.vue'
import ProductList from './components/ProductList.vue'
import TopHeader from './components/TopHeader.vue'
import { useShopStore } from './stores/shopStore'
import UserAction, { type ActionItem } from './components/UserAction.vue'
import type { Product } from './types/Product'

const env = window.__ENV__ || {}

const shopStore = useShopStore()

const totalProducts = computed(() => {
  let total = 0
  shopStore.cart.forEach((product) => {
    total += product.quantity
  })
  return total
})

const initialProducts: Product[] = [
  {
    name: 'oil',
    description: 'oil',
    image: {
      source: `${env.CDN_URL}/product-images?product=oil`, alternativeText: 'oil',
      text: '',
      link: ''
    },
    price: NaN,
    id: '1',
    quantity: 1,
  },
  {
    name: 'coke',
    description: 'coke',
    image: {
      source: `${env.CDN_URL}/product-images?product=coke`, alternativeText: 'coke',
      text: '',
      link: ''
    },
    price: NaN,
    id: '12',
    quantity: 1,
  },
  {
    name: 'blue roll',
    description: 'blue roll',
    image: {
      source: `${env.CDN_URL}/product-images?product=blue_roll`,
      alternativeText: 'blue_roll',
      text: '',
      link: ''
    },
    price: NaN,
    id: '123',
    quantity: 1,
  },
  {
    name: 'boxes',
    description: 'boxes',
    image: {
      source: `${env.CDN_URL}/product-images?product=boxes`, alternativeText: 'boxes',
      text: '',
      link: ''
    },
    price: NaN,
    id: '1234',
    quantity: 1,
  },
]

shopStore.setProducts(initialProducts)

const searchQuery = ref('')

const filteredProducts = computed(() => {
  if (!searchQuery.value) return shopStore.products
  return shopStore.products.filter((p) =>
    p.name.toLowerCase().includes(searchQuery.value.toLowerCase()),
  )
})

const filterProducts = (e: Event) => {
  e.preventDefault()
}

const basketButton = computed<ActionItem>(() => ({
  type: "router-link",
  icon: ref("shopping_basket"),
  style: "floating",
  URL: "/basket",
  text: `View Basket (${totalProducts.value})`,
}))
</script>

<template>
  <TopHeader />
  <br />
  <main>
    <form @submit="filterProducts">
      <input name="product-search" class="text-card" type="text" placeholder="Search products" v-model="searchQuery" />
    </form>
    <ProductList :products="filteredProducts" />
    <FooterCard />
    <UserAction actionLocation="center" :actions="[basketButton]"/>
  </main>
</template>
