<template>
  <v-container fluid>
    <v-responsive>
      <v-row class="d-flex justify-center">
        <v-col cols="auto">

          <page-card :title="$t('geo_ip.title')">
            <template #pageInfo>
              <div>{{ $t('geo_ip.p1') }}</div>
            </template>

            <v-list>
              <v-list-item>
                <v-list-item-title>{{ $t('geo_ip.your_ip') }} <span class="v-code">{{ auth.user.ip }}</span></v-list-item-title>
                <v-list-item-title>
                  {{ $t('geo_ip.your_location') }} 
                  <span class="v-code">{{ auth.user.geo_ip_location }}</span>
                  <span class="fi ml-1" :class="'fi-' + auth.user.geo_ip_country_iso_code.toLowerCase()" style="height: 1.5rem; padding: 0.2em 0.4em;"></span>
                </v-list-item-title>
              </v-list-item>
            </v-list>

          </page-card>

        </v-col>
      </v-row>
    </v-responsive>
  </v-container>
</template>

<script lang="ts" setup>
import auth from '@/auth'
</script>
