<template>
  <div
    class="bg-gray-800 min-h-screen flex flex-col items-center justify-center px-6 sm:px-8 lg:px-12 py-10 bg-gray-100">
    <img src="./assets/favolotto.png" alt="Favolotto" class="w-24 h-24 mb-6" />
    <h1 class="text-4xl font-sans font-bold text-indigo-400 mb-6 text-center">Favolotto</h1>

    <nav class="flex gap-2 mb-10">
      <a v-for="p in pages" :key="p.id" :href="'#/' + p.id"
        :class="['px-4 py-2 rounded-md font-semibold transition',
          page === p.id ? 'bg-indigo-600 text-white' : 'text-indigo-300 hover:bg-gray-700']">
        {{ p.label }}
      </a>
    </nav>

    <PlayerPage v-if="page === 'player'" />
    <SongsPage v-else-if="page === 'songs'" :tag="prefillTag" />
    <TagsPage v-else-if="page === 'tags'" @associate="associate" />
  </div>
</template>

<script>
import { onMounted, onUnmounted, ref } from 'vue';
import PlayerPage from '@/components/PlayerPage.vue';
import SongsPage from '@/components/SongsPage.vue';
import TagsPage from '@/components/TagsPage.vue';

const pages = [
  { id: 'songs', label: 'Songs' },
  { id: 'player', label: 'Player' },
  { id: 'tags', label: 'Read tags' },
];

// current page from the URL hash (#/songs, #/tags)
const pageFromHash = () => {
  const id = window.location.hash.replace(/^#\//, '');
  return pages.some((p) => p.id === id) ? id : 'songs';
};

export default {
  components: { PlayerPage, SongsPage, TagsPage },
  setup() {
    const page = ref(pageFromHash());
    const prefillTag = ref('');

    const onHashChange = () => { page.value = pageFromHash(); };
    onMounted(() => window.addEventListener('hashchange', onHashChange));
    onUnmounted(() => window.removeEventListener('hashchange', onHashChange));

    // open the songs page with the tag ready to get a song
    const associate = (tag) => {
      prefillTag.value = tag;
      window.location.hash = '#/songs';
    };

    return { pages, page, prefillTag, associate };
  },
};
</script>

<style computed>
@import "tailwindcss";
</style>
