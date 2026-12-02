<template>
  <v-container fluid>
    <v-responsive>
      <v-row class="d-flex justify-center">
        <v-col cols="auto">

          <page-card :title="$t('organization.title')">

            <template #pageInfo>
              <div>{{ $t('organization.p1') }}</div>
              <div>{{ $t('organization.p2') }}</div>
              <div>{{ $t('organization.p3') }}</div>
            </template>

            <v-row class="ga-8 mt-4">
              <v-col cols="auto">
                <lysinc-emp-treeview @selected="(e: Employee | undefined) => selectedEmployee = e" />
              </v-col>
              <v-col>
                <lysinc-emp-profile :employee="selectedEmployee" />
              </v-col>
            </v-row>

          </page-card>

        </v-col>
      </v-row>
    </v-responsive>
  </v-container>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import { type Employee } from '@/types/lysinc'

const selectedEmployee = ref<Employee | undefined>(undefined)

</script>
