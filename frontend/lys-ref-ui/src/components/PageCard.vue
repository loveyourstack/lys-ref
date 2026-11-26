<template>
  <v-card variant="flat">
    
    <v-card-title>
      <h1 class="page-title">{{ props.title }}</h1>
    </v-card-title>

    <v-card-text>

      <div v-if="$slots.pageInfo" class="page-info">
        <slot name="pageInfo" />
      </div>

      <slot /> <!-- default slot for page content -->

    </v-card-text>
  </v-card>
</template>

<script lang="ts" setup>

const props = defineProps<{
  title: string
}>()

</script>

<style scoped>
.page-info {
  font-size: 0.9rem;
  line-height: 1.5rem;
  margin-bottom: 0.7rem;
  margin-top: 0.4rem;
}

.page-title {
  font-size: 1.5rem;
  font-weight: bold;
  line-height: 2rem;
  margin-bottom: 0.4rem;
  margin-top: 0.7rem;
  overflow-wrap: anywhere;
  white-space: normal;
}
</style>