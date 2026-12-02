<template>
  <v-container fluid>
    <v-responsive>
      <v-row class="d-flex justify-center">
        <v-col cols="auto">

          <page-card :title="$t('exchange_rates.title')">
            <template #pageInfo>
              <div>{{ $t('exchange_rates.p1') }}</div>
              <div>{{ $t('exchange_rates.p2') }}</div>
            </template>

            <ecb-exchange-rate-table />

          </page-card>

        </v-col>
      </v-row>
    </v-responsive>
  </v-container>
</template>

<script lang="ts" setup>
</script>
