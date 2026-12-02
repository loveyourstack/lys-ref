<template>
  <v-container fluid>
    <v-responsive>
      <v-row class="d-flex justify-center">
        <v-col cols="auto">

          <page-card :title="$t('plos_documents.title')">

            <template #pageInfo>
              <div>{{ $t('plos_documents.p1') }}</div>
              <i18n-t scope="global" keypath="plos_documents.p2" tag="div">
                <template #FTS>
                  <a href="https://www.postgresql.org/docs/current/textsearch.html" target="_blank" rel="noopener noreferrer">{{ $t('plos_documents.fts') }}</a>
                </template>
              </i18n-t>
              <div>{{ $t('plos_documents.p3') }}</div>
            </template>

            <plos-document-form />

          </page-card>

        </v-col>
      </v-row>
    </v-responsive>
  </v-container>
</template>

<script lang="ts" setup>
</script>
