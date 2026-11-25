<template>
  <v-form ref="genForm" class="mt-6" @submit.prevent="search">
    <div class="d-flex ga-4 align-center">
      <v-text-field label="Query text" v-model="qryText" clearable
        placeholder="medicine" max-width="400"
        :rules="[(v: string) => !!v || 'Query text is required',
          (v: string) => v.length <= 100 || 'Query text must be 100 characters or less']"
      ></v-text-field>
      <v-btn type="submit" class="mb-2" color="primary" :loading="searching">{{ $t('actions.search') }}</v-btn>
    </div>
  </v-form>

  <v-card variant="flat" class="mt-2">
    <v-card-title class="ps-0">{{ $t('plos_documents.search_results') }}</v-card-title>
    <v-card-text class="ps-0" v-if="results.length > 0">
      <v-table>
        <thead>
          <tr>
            <th>Rank</th>
            <th>Title</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="result in results" :key="result.id">
            <td>{{ formatterDec2.format(result.rank) }}</td>
            <td>{{ result.title }}</td>
          </tr>
        </tbody>
      </v-table>
    </v-card-text>
    <v-card-text class="ps-0" v-else>
      <div class="mt-2 dt-subtitle">{{ $t('plos_documents.search_results_placeholder') }}</div>
    </v-card-text>
  </v-card>

</template>

<script lang="ts" setup>
import { ref } from 'vue'
import { type VForm } from 'vuetify/components'
import ax from '@/api'
import { type SearchResult } from '@/types/plos'

const genForm = ref<InstanceType<typeof VForm>>()
const qryText = ref('')
const searchUrl = '/a/plos/documents/search'
const searching = ref(false)

const results = ref<SearchResult[]>([])
const formatterDec2 = new Intl.NumberFormat(undefined , { maximumFractionDigits: 2, minimumFractionDigits: 2})

async function search() {
  const result = await genForm.value?.validate()
  if (!result?.valid) { return }

  searching.value = true
  ax.get(searchUrl, { params: { q: qryText.value } })
    .then(resp => {
      results.value = resp.data.data ?? []
    })
    .catch() // handled by interceptor
    .finally(() => searching.value = false)
}

</script>
