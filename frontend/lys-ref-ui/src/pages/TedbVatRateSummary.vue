<template>
  <v-container fluid>
    <v-responsive>
      <v-row class="d-flex justify-center">
        <v-col cols="auto">

          <page-card :title="$t('vat_rates.title')">
            <template #pageInfo>
              <div>{{ $t('vat_rates.p1') }}</div>
              <div>{{ $t('vat_rates.p2') }}</div>
              <div>{{ $t('vat_rates.p3') }}</div>
            </template>

            <tedb-vr-summary-table />

          </page-card>

        </v-col>
      </v-row>
    </v-responsive>
  </v-container>
</template>

<script lang="ts" setup>
</script>
