<template>
  <v-container fluid>
    <v-responsive>
      <v-row class="d-flex justify-center">
        <v-col cols="auto">

          <page-card :title="$t('generation.title')">
            <template #pageInfo>
              <div>{{ $t('generation.p1') }}</div>
            </template>

            <dm-gen-form @generated="refreshSavedCamps = String(Date.now())" />

            <v-row class="mt-4">
              <v-col cols="auto">
                <div class="text-headline-small">{{ $t('generation.saved_campaigns') }}</div>
              </v-col>
            </v-row>

            <dm-gen-saved-camps :refresh="refreshSavedCamps" /> 

          </page-card>

        </v-col>
      </v-row>
    </v-responsive>
  </v-container>
</template>

<script lang="ts" setup>
import { ref, onMounted } from 'vue'

const refreshSavedCamps = ref('')

onMounted(() => {
  refreshSavedCamps.value = String(Date.now())
})

</script>
