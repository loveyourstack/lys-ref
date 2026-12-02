<template>
  <v-container fluid>
    <v-responsive>
      <v-row class="d-flex justify-center">
        <v-col cols="auto">

          <page-card :title="$t('xr_performance.title')">

            <template #pageInfo>
              <div>{{ $t('xr_performance.p1') }}</div>
              <div>{{ $t('xr_performance.p2') }}</div>
            </template>

            <ecb-xr-performance-chart />

          </page-card>

        </v-col>
      </v-row>
    </v-responsive>
  </v-container>
</template>

<script lang="ts" setup>
</script>
