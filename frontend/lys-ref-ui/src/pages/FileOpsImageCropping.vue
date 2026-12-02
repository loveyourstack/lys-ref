<template>
  <v-container fluid>
    <v-responsive>
      <v-row class="d-flex justify-center">
        <v-col cols="auto">

          <page-card :title="$t('image_cropping.title')">

            <template #pageInfo>
              <i18n-t scope="global" keypath="image_cropping.p1" tag="div">
                <template #CropperJs>
                  <a href="https://github.com/fengyuanchen/cropperjs" target="_blank" rel="noopener noreferrer">Cropper.js</a> 
                </template>
              </i18n-t>

              <div>{{ $t('image_cropping.p2') }}</div>
              <div>{{ $t('image_cropping.p3') }}</div>
              <div>{{ $t('image_cropping.p4') }}</div>
            </template>

            <profile-pic-form class="mt-6"></profile-pic-form>
          </page-card>

        </v-col>
      </v-row>
    </v-responsive>
  </v-container>
</template>

<script lang="ts" setup>
</script>

