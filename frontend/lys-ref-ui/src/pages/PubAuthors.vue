<template>
  <v-container fluid>
    <v-responsive>
      <v-row class="d-flex justify-center">
        <v-col cols="auto">

          <page-card :title="$t('authors.title')">
            <template #pageInfo>
              <div>{{ $t('authors.p1') }}</div>
              <div>{{ $t('authors.p2') }}</div>

              <i18n-t scope="global" keypath="authors.p3" tag="div">
                <template #restoreIcon>
                  <v-icon small color="secondary" icon="mdi-restore"></v-icon>
                </template>
              </i18n-t>

              <i18n-t scope="global" keypath="authors.p4" tag="div">
                <template #showUpdateHistIcon>
                  <v-icon small color="secondary" icon="mdi-history"></v-icon>
                </template>
              </i18n-t>
            </template>

            <pub-author-table />

          </page-card>

        </v-col>
      </v-row>
    </v-responsive>
  </v-container>
</template>

<script lang="ts" setup>
</script>
