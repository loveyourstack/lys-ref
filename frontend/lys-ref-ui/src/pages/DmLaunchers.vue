<template>
  <v-container fluid>
    <v-responsive>
      <v-row class="d-flex justify-center">
        <v-col cols="auto">

          <page-card :title="$t('launchers.title')">

            <template #pageInfo>
              <div>{{ $t('launchers.p1') }}</div>
              <div>{{ $t('launchers.p2') }}</div>
              <div>{{ $t('launchers.p3') }}</div>
              <div>{{ $t('launchers.p4') }}</div>
              <div>{{ $t('launchers.p5') }}
                <ul class="mt-1 mb-1">
                  <li>{{ $t('launchers.p5_list.item_1') }}</li>
                  <li>{{ $t('launchers.p5_list.item_2') }}</li>
                  <li>{{ $t('launchers.p5_list.item_3') }}</li>
                </ul>
              </div>
            </template>

            <v-tabs v-model="selectedTab" density="comfortable" class="mb-4">
              <v-tab value="fb">Facebook</v-tab>
              <v-tab value="gads">Google Ads</v-tab>
            </v-tabs>

            <v-window v-model="selectedTab">

              <v-window-item value="fb">
                <dm-launch-fb-table />
              </v-window-item>

              <v-window-item value="gads">
                <dm-launch-gads-table />
              </v-window-item>

            </v-window>

          </page-card>

        </v-col>
      </v-row>
    </v-responsive>
  </v-container>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import { useJsonLs } from 'lys-vue'

const selectedTab = ref('fb')

useJsonLs({
  lsKey: 'launchers',
  refs: {
    selectedTab,
  },
})

</script>
