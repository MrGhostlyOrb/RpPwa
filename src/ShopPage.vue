<script setup lang="ts">
import { computed, ref } from 'vue'
import FooterCard from './components/FooterCard.vue'
import type { Product } from './components/ProductCard.vue'
import ProductList from './components/ProductList.vue'
import TopHeader from './components/TopHeader.vue'
import { useShopStore } from './stores/shopStore'

const env = window.__ENV__ || {}
console.log(env)

declare global {
  interface Window {
    __ENV__?: {
      CDN_URL?: string
    }
  }
}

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
    image: { source: `${env.CDN_URL}/product-images?product=oil`, alternativeText: 'oil' },
    price: 12,
    id: '1',
    quantity: 1,
  },
  {
    name: 'coke',
    description: 'coke',
    image: { source: `${env.CDN_URL}/product-images?product=coke`, alternativeText: 'coke' },
    price: 15,
    id: '12',
    quantity: 1,
  },
  {
    name: 'blue roll',
    description: 'blue roll',
    image: {
      source: `${env.CDN_URL}/product-images?product=blue_roll`,
      alternativeText: 'blue_roll',
    },
    price: 12,
    id: '123',
    quantity: 1,
  },
  {
    name: 'boxes',
    description: 'boxes',
    image: { source: `${env.CDN_URL}/product-images?product=boxes`, alternativeText: 'boxes' },
    price: 12,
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
</script>

<template>
  <TopHeader />
  <br />
  <main>
    <form @submit="filterProducts">
      <input class="text-card" type="text" placeholder="Search products" v-model="searchQuery" />
    </form>
    <ProductList :products="filteredProducts" />
    <FooterCard />
    <router-link class="floating-action action" style="padding: 10px" to="/basket"
      ><span class="material-icons" style="padding-right: 5px">shopping_basket</span>View Basket ({{
        totalProducts
      }})</router-link
    >
  </main>
</template>

<style scoped>
header {
  line-height: 1.5;
}

.logo {
  display: block;
  margin: 0 auto 2rem;
}

@media (min-width: 1024px) {
  header {
    display: flex;
    place-items: center;
    padding-right: calc(var(--section-gap) / 2);
  }

  .logo {
    margin: 0 2rem 0 0;
  }

  header .wrapper {
    display: flex;
    place-items: flex-start;
    flex-wrap: wrap;
  }
}
</style>
