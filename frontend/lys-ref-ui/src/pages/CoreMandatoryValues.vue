<template>
  <v-container fluid>
    <v-responsive>
      <v-row class="d-flex justify-center">
        <v-col cols="auto">

          <page-card :title="$t('mandatory_values.title')">

            <template #pageInfo>
              <div>{{ $t('mandatory_values.p1') }}</div>
              <div>
                {{ $t('mandatory_values.p2') }}
                <ul class="mt-1 mb-1">
                  <li>{{ $t('mandatory_values.p2_list.item_1') }}</li>
                  <li>{{ $t('mandatory_values.p2_list.item_2') }}</li>
                  <li>{{ $t('mandatory_values.p2_list.item_3') }}</li>
                  <li>{{ $t('mandatory_values.p2_list.item_4') }}</li>
                  <li>{{ $t('mandatory_values.p2_list.item_5') }}</li>
                </ul>
              </div>
            </template>

            <core-mandatory-value-table />
          </page-card>

        </v-col>
      </v-row>
    </v-responsive>
  </v-container>
</template>

<script lang="ts" setup>
</script>
