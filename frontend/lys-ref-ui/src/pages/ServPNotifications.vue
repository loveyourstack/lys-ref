<template>
  <v-container fluid>
    <v-responsive>
      <v-row class="d-flex justify-center">
        <v-col cols="auto">

          <page-card :title="$t('notifications.title')">

            <template #pageInfo>
              <div>{{ $t('notifications.p1') }}</div>
              <div>{{ $t('notifications.p2') }}</div>
              <div>{{ $t('notifications.p3') }}</div>
            </template>

            <v-list>
              <v-list-item>
                <v-btn color="info" @click="addNotification('Info')">{{ $t('notifications.add_info') }}</v-btn>
              </v-list-item>
              <v-list-item>
                <v-btn color="warning" @click="addNotification('Warning')">{{ $t('notifications.add_warning') }}</v-btn>
              </v-list-item>
            </v-list>

          </page-card>

        </v-col>
      </v-row>
    </v-responsive>
  </v-container>
</template>

<script lang="ts" setup>
import ax from '@/api'

const baseUrl = '/a/system/notifications/add-fake'

function addNotification(type: string) {
  ax.post(`${baseUrl}?type=${type}`)
}
</script>
