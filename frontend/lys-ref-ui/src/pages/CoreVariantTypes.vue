<template>
  <v-container fluid>
    <v-responsive>
      <v-row class="d-flex justify-center">
        <v-col cols="auto">

          <page-card :title="$t('variants.title')">

            <template #pageInfo>
              <div>{{ $t('variants.p1') }}</div>
            </template>

            <core-variant-type-table />

          </page-card>
          
        </v-col>
      </v-row>
    </v-responsive>
  </v-container>
</template>

<script lang="ts" setup>
</script>
