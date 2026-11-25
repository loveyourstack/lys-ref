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