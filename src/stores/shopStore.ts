import { defineStore } from 'pinia'
import type { Product } from '../components/ProductCard.vue'
import { watch } from 'vue'

export const useShopStore = defineStore('shop', {
  state: () => ({
    cart: [] as Array<Product>,
    products: [] as Array<Product>,
  }),
  actions: {
    addToCart(product: Product) {
      const item = this.cart.find((p) => p.id === product.id)
      if (item) {
        item.quantity += 1
      } else {
        this.cart.push(product)
      }
    },
    removeFromCart(productId: string) {
      this.cart = this.cart.filter((p) => p.id !== productId)
    },
    setProducts(products: Array<Product>) {
      this.products = products
    },
    loadCartFromSession() {
      const saved = sessionStorage.getItem('basket')
      if (saved) {
        try {
          this.cart = JSON.parse(saved)
        } catch {
          this.cart = []
        }
      }
    },
    saveCartToSession() {
      sessionStorage.setItem('basket', JSON.stringify(this.cart))
    },
    clearCart() {
      this.cart = []
      this.saveCartToSession()
    },
  },
})

export function useShopStoreWithSessionSync() {
  const store = useShopStore()
  store.loadCartFromSession()
  watch(
    () => store.cart,
    () => {
      store.saveCartToSession()
    },
    { deep: true },
  )

  return store
}
