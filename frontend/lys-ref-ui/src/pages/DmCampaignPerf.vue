<template>
  <v-container fluid>
    <v-responsive>
      <v-row class="d-flex justify-center">
        <v-col cols="auto">

          <page-card :title="$t('campaign_perf.title')">

            <template #pageInfo>
              <div>{{ $t('campaign_perf.p1') }}</div>
              <div>{{ $t('campaign_perf.p2') }}</div>
            </template>

            <dm-camp-perf-table />
          </page-card>

        </v-col>
      </v-row>
    </v-responsive>
  </v-container>
</template>

<script lang="ts" setup>
</script>
