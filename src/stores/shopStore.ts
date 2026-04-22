import { defineStore } from 'pinia'
import type { Product } from '../types/Product'
import type { Category } from '../types/Category'

export const useShopStore = defineStore('shop', {
  state: () => ({
    cart: [] as Array<Product>,
    products: [] as Array<Product>,
    categories: [] as Array<Category>,
  }),
  actions: {
    addToCart(product: Product) {
      const item = this.cart.find((p) => p.id === product.id)
      if (item) {
        item.quantity += 1
      } else {
        this.cart.push({ ...product, quantity: 1 })
      }
    },
    removeFromCart(productId: string) {
      this.cart = this.cart.filter((p) => p.id !== productId)
    },
    setProducts(products: Array<Product>) {
      this.products = products
    },
    setCategories(categories: Array<Category>) {
      this.categories = categories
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
