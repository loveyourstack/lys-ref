<template>
  <v-container fluid>
    <v-responsive>
      <v-row class="d-flex justify-center">
        <v-col cols="auto">

          <page-card :title="$t('internal_view.title')">

            <template #pageInfo>
              <div>{{ $t('internal_view.p1') }}</div>
              <div>{{ $t('internal_view.p2') }}</div>
              <div>{{ $t('internal_view.p3') }}</div>
              <div>{{ $t('internal_view.p4') }}</div>
            </template>

            <v-row class="mt-4">
              <v-col>
                <supp-employee-table :internal="true" />
              </v-col>
            </v-row>

            <v-row class="mt-4">
              <v-col>
                <supp-product-table :internal="true" />
              </v-col>
            </v-row>

          </page-card>

        </v-col>
      </v-row>
    </v-responsive>
  </v-container>
</template>

<script lang="ts" setup>
</script>
