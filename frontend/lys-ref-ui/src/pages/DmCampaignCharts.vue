<template>
  <v-container fluid>
    <v-responsive>
      <v-row class="d-flex justify-center">
        <v-col cols="auto">

          <page-card :title="$t('campaign_charts.title')">

            <template #pageInfo>
              <div>{{ $t('campaign_charts.p1') }}</div>
              <div>{{ $t('campaign_charts.p2') }}</div>
            </template>

            <dm-camp-budget-charts />

            <dm-camp-perf-summ-chart />

          </page-card>

        </v-col>
      </v-row>
    </v-responsive>
  </v-container>
</template>

<script lang="ts" setup>
</script>
