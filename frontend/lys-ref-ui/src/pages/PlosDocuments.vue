<template>
  <v-container fluid>
    <v-responsive>
      <v-row density="compact" class="mt-2">
        <v-col cols="auto">
          <v-card variant="flat">
            <v-card-text class="pb-0">
              <span class="dt-title">{{ $t('plos_documents.title') }}</span>
              <div class="dt-subtitle mt-5">{{ $t('plos_documents.p1') }}</div>
              <i18n-t scope="global" keypath="plos_documents.p2" tag="div" class="dt-subtitle">
                <template #FTS>
                  <a href="https://www.postgresql.org/docs/current/textsearch.html" target="_blank" rel="noopener noreferrer">{{ $t('plos_documents.fts') }}</a>
                </template>
              </i18n-t>
              <div class="dt-subtitle">{{ $t('plos_documents.p3') }}</div>
            </v-card-text>
          </v-card>
        </v-col>
      </v-row>

      <plos-document-form />

    </v-responsive>
  </v-container>
</template>

<script lang="ts" setup>
</script>
