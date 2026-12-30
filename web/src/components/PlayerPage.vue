<template>
  <div class="w-full max-w-lg md:max-w-2xl lg:max-w-4xl">
    <div class="bg-white p-8 rounded-lg shadow-lg mb-12">
      <p class="text-sm font-medium uppercase tracking-wide text-gray-400">{{ stateLabel }}</p>
      <p class="text-2xl font-semibold text-gray-700 mt-1 mb-6 break-all">
        {{ status.song || 'Nothing is playing' }}
      </p>

      <div class="flex flex-wrap gap-4">
        <button v-if="status.state === 'paused'" @click="command('resume')"
          class="cursor-pointer bg-indigo-600 text-white font-semibold px-5 py-3 rounded-md inline-flex items-center gap-2 hover:bg-indigo-700 transition">
          <svg class="inline w-4 h-4 fill-current" viewBox="0 0 16 16" aria-hidden="true"><path d="M4 2.5v11l9-5.5z" /></svg> Resume
        </button>
        <button v-else @click="command('pause')" :disabled="status.state !== 'playing'"
          class="cursor-pointer bg-indigo-600 text-white font-semibold px-5 py-3 rounded-md inline-flex items-center gap-2 hover:bg-indigo-700 transition disabled:opacity-40 disabled:cursor-not-allowed">
          <svg class="inline w-4 h-4 fill-current" viewBox="0 0 16 16" aria-hidden="true"><path d="M3 2h3.5v12H3zM9.5 2H13v12H9.5z" /></svg> Pause
        </button>
        <button @click="command('stop')" :disabled="status.state === 'stopped'"
          class="cursor-pointer bg-gray-300 text-black font-semibold px-5 py-3 rounded-md inline-flex items-center gap-2 hover:bg-gray-400 transition disabled:opacity-40 disabled:cursor-not-allowed">
          <svg class="inline w-4 h-4 fill-current" viewBox="0 0 16 16" aria-hidden="true"><path d="M3 3h10v10H3z" /></svg> Stop
        </button>
        <button @click="command('volume')"
          class="cursor-pointer ml-auto border border-indigo-600 text-indigo-600 font-semibold px-5 py-3 rounded-md inline-flex items-center gap-2 hover:bg-indigo-50 transition">
          Volume {{ status.volume }}%
        </button>
      </div>

      <p v-if="error" class="mt-4 text-sm text-red-500">{{ error }}</p>
    </div>

    <h2 class="text-2xl font-semibold text-indigo-300 mb-6 text-center">Choose a song</h2>

    <p v-if="songs.length === 0" class="bg-white rounded-lg shadow-lg p-8 text-center text-gray-500">
      No songs yet: add one from the Songs page.
    </p>

    <ul v-else class="bg-white rounded-lg shadow-lg divide-y divide-gray-200">
      <li v-for="song in songs" :key="song.nfc_tag"
        :class="['flex items-center gap-4 p-4', isCurrent(song) ? 'bg-indigo-50' : '']">
        <button @click="play(song)" :title="'Play ' + song.name"
          class="cursor-pointer shrink-0 w-10 h-10 rounded-full bg-indigo-600 text-white hover:bg-indigo-700 transition flex items-center justify-center">
          <svg class="inline w-4 h-4 fill-current" viewBox="0 0 16 16" aria-hidden="true"><path d="M4 2.5v11l9-5.5z" /></svg>
        </button>
        <div class="min-w-0">
          <p :class="['break-all', isCurrent(song) ? 'font-semibold text-indigo-700' : 'text-gray-700']">
            {{ song.name }}</p>
          <p class="text-xs text-gray-400 font-mono">{{ song.nfc_tag }}</p>
        </div>
        <span v-if="isCurrent(song)" class="ml-auto text-sm text-indigo-500 whitespace-nowrap">{{ stateLabel }}</span>
      </li>
    </ul>
  </div>
</template>

<script>
import { usePolling } from "@/composables/usePolling";
import axios from 'axios';
import { computed, ref } from 'vue';

const stateLabels = { playing: 'Playing', paused: 'Paused', stopped: 'Stopped' };

export default {
  setup() {
    const status = ref({ state: 'stopped', song: '', volume: 0 });
    const songs = ref([]);
    const error = ref('');

    const fetchStatus = async () => {
      status.value = (await axios.get('/api/v1/player')).data;
    };
    const fetchSongs = async () => {
      songs.value = (await axios.get('/api/v1/songs')).data;
    };
    usePolling(fetchStatus, 1000);
    usePolling(fetchSongs, 10000);

    // run an API call, then refresh the status right away
    const call = async (fn) => {
      error.value = '';
      try {
        await fn();
        await fetchStatus();
      } catch (e) {
        error.value = e.response?.data || e.message;
      }
    };

    const play = (song) => call(() => axios.post('/api/v1/player/play', { nfc_tag: song.nfc_tag }));
    const command = (cmd) => call(() => axios.post(`/api/v1/player/${cmd}`));

    const isCurrent = (song) => status.value.state !== 'stopped' && status.value.song === song.name;
    const stateLabel = computed(() => stateLabels[status.value.state] || status.value.state);

    return { status, songs, error, stateLabel, play, command, isCurrent };
  },
};
</script>
