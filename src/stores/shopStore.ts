import { defineStore } from 'pinia'
import type { Product } from '../types/Product'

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
          console.log('Loaded cart:', this.cart)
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
