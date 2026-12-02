<template>
  <v-container fluid>
    <v-responsive>
      <v-row class="d-flex justify-center">
        <v-col cols="auto">

          <page-card :title="$t('verticals.title')">

            <template #pageInfo>
              <div>{{ $t('verticals.p1') }}</div>

              <i18n-t scope="global" keypath="verticals.p2" tag="div">
                <template #viewCampsIcon>
                  <v-icon color="secondary" icon="mdi-bullhorn-outline"></v-icon>
                </template>
              </i18n-t>
              
              <div>{{ $t('verticals.p3') }}</div>
            </template>

            <dm-vertical-table />
          </page-card>

        </v-col>
      </v-row>
    </v-responsive>
  </v-container>
</template>

<script lang="ts" setup>
</script>
