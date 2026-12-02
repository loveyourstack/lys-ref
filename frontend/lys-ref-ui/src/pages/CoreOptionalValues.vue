<template>
  <v-container fluid>
    <v-responsive>
      <v-row class="d-flex justify-center">
        <v-col cols="auto">

          <page-card :title="$t('optional_values.title')">

            <template #pageInfo>
              <div>{{ $t('optional_values.p1') }}</div>
            </template>

            <core-optional-value-table />

          </page-card>
          
        </v-col>
      </v-row>
    </v-responsive>
  </v-container>
</template>

<script lang="ts" setup>
</script>
