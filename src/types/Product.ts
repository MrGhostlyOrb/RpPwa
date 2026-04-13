import type { ImageItem } from "./ImageItem"

export type Product = {
  name: string
  description: string
  price: number
  image: ImageItem
  id: string
  quantity: number
}
