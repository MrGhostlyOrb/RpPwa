<script setup lang="ts">
export type ListCardItem = {
  URL: string | undefined
  URLText: string
  text: string
}

defineProps<{
  listCardItems: ListCardItem[]
}>()
</script>

<template>
  <div class="list-card">
    <ul class="list-card-link" v-for="(item, index) in listCardItems" :key="index">
      <li style="margin: 5px">
        <p>{{ item.text }}</p>
        <a :href="item.URL">{{ item.URLText }}</a>
      </li>
    </ul>
  </div>
</template>
