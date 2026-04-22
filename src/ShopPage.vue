<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import FooterCard from './components/FooterCard.vue'
import TopHeader from './components/TopHeader.vue'
import { useShopStore } from './stores/shopStore'
import UserAction, { type ActionItem } from './components/UserAction.vue'
import TopNavigation from './components/TopNavigation.vue'
import TextCard from './components/TextCard.vue'
import type { Category } from './types/Category'
import CategoryList from './components/CategoryList.vue'

const env = window.__ENV__ || {}

const shopStore = useShopStore()

const totalProducts = computed(() => {
  let total = 0
  shopStore.cart.forEach((product) => {
    total += product.quantity
  })
  return total
})

const initialCategories: Category[] = [
  {
    name: 'oil',
    description: 'oil',
    image: {
      source: `${env.CDN_URL}/product-images?product=oil`, alternativeText: 'oil',
      text: '',
      link: ''
    },
  },
  {
    name: 'coke',
    description: 'coke',
    image: {
      source: `${env.CDN_URL}/product-images?product=coke`, alternativeText: 'coke',
      text: '',
      link: ''
    },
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
  },
  {
    name: 'boxes',
    description: 'boxes',
    image: {
      source: `${env.CDN_URL}/product-images?product=boxes`, alternativeText: 'boxes',
      text: '',
      link: ''
    },
  },
]

onMounted(()=>{
  shopStore.setCategories(initialCategories)
})


// const searchQuery = ref('')

// const filteredProducts = computed(() => {
//   if (!searchQuery.value) return shopStore.products
//   return shopStore.products.filter((p) =>
//     p.name.toLowerCase().includes(searchQuery.value.toLowerCase()),
//   )
// })

// const filterProducts = (e: Event) => {
//   e.preventDefault()
// }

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
  <TopNavigation />
  <!-- <form @submit="filterProducts">
      <input name="product-search" class="text-card" type="text" placeholder="Search products" v-model="searchQuery" />
    </form> -->
  <br />
  <main>
    <TextCard title="Shop by Category" :actionLocation="'center'" class="green-background center"/>
    <CategoryList :categories="shopStore.categories" />
    <FooterCard />
    <UserAction actionLocation="center" :actions="[basketButton]"/>
  </main>
</template>
