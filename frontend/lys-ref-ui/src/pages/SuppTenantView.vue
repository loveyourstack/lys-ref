<template>
  <v-container fluid>
    <v-responsive>
      <v-row class="d-flex justify-center">
        <v-col cols="auto">

          <page-card :title="$t('tenant_view.title')">

            <template #pageInfo>
              <div>{{ $t('tenant_view.p1') }}</div>
              <div>{{ $t('tenant_view.p2') }}</div>
              <div>{{ $t('tenant_view.p3') }}</div>
            </template>

            <div v-if="suppStore.selectedEmpEmail" id="logged-in-email" class="mt-4"><v-icon>mdi-account</v-icon> {{ suppStore.selectedEmpEmail }}</div>

            <v-row class="mt-4">
              <v-col>
                <supp-employee-table v-if="suppStore.selectedEmpEmail" :internal="false" />
                <div v-else>
                  <div class="dt-title">{{ $t('supplier_employees.title') }}</div>
                  <div class="dt-subtitle">{{ $t('tenant_view.please_login') }}</div>
                </div>
              </v-col>
            </v-row>

            <v-row class="mt-4">
              <v-col>
                <supp-product-table v-if="suppStore.selectedEmpEmail" :internal="false" />
                <div v-else>
                  <div class="dt-title">{{ $t('supplier_products.title') }}</div>
                  <div class="dt-subtitle">{{ $t('tenant_view.please_login') }}</div>
                </div>
              </v-col>
            </v-row>

          </page-card>

        </v-col>
      </v-row>
    </v-responsive>
  </v-container>
</template>

<script lang="ts" setup>
import { useSupplierStore } from '@/stores/supplier'

const suppStore = useSupplierStore()

</script>

<style scoped>
#logged-in-email {
  font-size: 1.25rem;
  color: rgb(var(--v-theme-primary));
  margin-top: 1.5rem;
}
</style>