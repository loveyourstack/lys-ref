<template>
  <v-container fluid>
    <v-responsive>
      <v-row class="d-flex justify-center">
        <v-col cols="auto">

          <page-card :title="$t('campaigns.title')">

            <template #pageInfo>
              <div>{{ $t('campaigns.p1') }}</div>
              <div>{{ $t('campaigns.p2') }}</div>
              <div>{{ $t('campaigns.p3') }}</div>
            </template>

            <dm-camp-table />
          </page-card>

        </v-col>
      </v-row>
    </v-responsive>
  </v-container>
</template>

<script lang="ts" setup>
</script>
