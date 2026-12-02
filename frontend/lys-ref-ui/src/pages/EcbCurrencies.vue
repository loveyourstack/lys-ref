<template>
  <v-container fluid>
    <v-responsive>
      <v-row class="d-flex justify-center">
        <v-col cols="auto">

          <page-card :title="$t('currencies.title')">
            <template #pageInfo>
              <div>{{ $t('currencies.p1') }}</div>
              <div>{{ $t('currencies.p2') }}</div>
              <div>{{ $t('currencies.p3') }}</div>
            </template>

            <ecb-currency-table />

          </page-card>

        </v-col>
      </v-row>
    </v-responsive>
  </v-container>
</template>

<script lang="ts" setup>
</script>
