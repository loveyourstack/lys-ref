<template>
  <v-container fluid>
    <v-responsive>
      <v-row class="d-flex justify-center">
        <v-col cols="auto">

          <page-card :title="$t('calendar.title')">

            <template #pageInfo>
              <div>{{ $t('calendar.p1') }}</div>
              <div>{{ $t('calendar.p2') }}</div>
            </template>

            <lysinc-hr-calendar class="mt-4" style="min-width: 900px;" />

          </page-card>

        </v-col>
      </v-row>
    </v-responsive>
  </v-container>
</template>

<script lang="ts" setup>
</script>
