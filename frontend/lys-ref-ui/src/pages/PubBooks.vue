<template>
  <v-container fluid>
    <v-responsive>
      <v-row class="d-flex justify-center">
        <v-col cols="auto">

          <page-card :title="$t('books.title')">
            <template #pageInfo>
              <div>{{ $t('books.p1') }}</div>
              <div>{{ $t('books.p2') }}</div>
            </template>

            <pub-book-table />

          </page-card>

        </v-col>
      </v-row>
    </v-responsive>
  </v-container>
</template>

<script lang="ts" setup>
</script>
