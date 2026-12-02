<template>
  <v-container fluid>
    <v-responsive>
      <v-row class="d-flex justify-center">
        <v-col> <!-- use full width -->

          <page-card :title="$t('schema_designer.title')">

            <template #pageInfo>
              <i18n-t scope="global" keypath="schema_designer.p1" tag="div">
                <template #VueFlow>
                  <a href="https://vueflow.dev/" target="_blank" rel="noopener noreferrer">Vue-Flow</a>
                </template>
              </i18n-t>
            </template>

            <core-schema-canvas />

          </page-card>

        </v-col>
      </v-row>
    </v-responsive>
  </v-container>
</template>

<script lang="ts" setup>
</script>
