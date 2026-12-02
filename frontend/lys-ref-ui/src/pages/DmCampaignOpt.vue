<template>
  <v-container fluid>
    <v-responsive>
      <v-row class="d-flex justify-center">
        <v-col cols="auto">

          <page-card :title="$t('optimizer.title')">

            <template #pageInfo>
              <div>{{ $t('optimizer.p1') }}</div>
              <div>{{ $t('optimizer.p2') }}
                <ul class="mt-1 mb-1">
                  <li>{{ $t('optimizer.p2_list.item_1') }}</li>
                  <li>{{ $t('optimizer.p2_list.item_2') }}</li>
                  <li>{{ $t('optimizer.p2_list.item_3') }}</li>
                  <li>{{ $t('optimizer.p2_list.item_4') }}</li>
                  <li>{{ $t('optimizer.p2_list.item_5') }}</li>
                </ul>
              </div>
            </template>

            <dm-camp-opt-table />
          </page-card>

        </v-col>
      </v-row>
    </v-responsive>
  </v-container>
</template>

<script lang="ts" setup>
</script>
