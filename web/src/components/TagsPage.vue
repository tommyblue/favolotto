<template>
  <div class="w-full max-w-lg md:max-w-2xl lg:max-w-4xl">
    <h2 class="text-2xl font-semibold text-indigo-300 mb-2 text-center">Read tags</h2>
    <p class="text-sm text-gray-400 mb-6 text-center">
      Last {{ reads.length }} NFC tags read, newest first. Updated every few seconds.
    </p>

    <p v-if="reads.length === 0" class="bg-white rounded-lg shadow-lg p-8 text-center text-gray-500">
      No tag read yet: put a tag on the reader.
    </p>

    <table v-else
      class="w-full border-collapse border border-gray-400 bg-white text-sm dark:border-gray-500 dark:bg-gray-800">
      <thead class="bg-gray-50 dark:bg-gray-700">
        <tr>
          <th v-for="h in ['When', 'NFC tag', 'Song']" :key="h"
            class="border border-gray-300 p-4 text-left font-semibold text-gray-900 dark:border-gray-600 dark:text-gray-200">
            {{ h }}</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="read in reads" :key="read.read_at + read.nfc_tag">
          <td class="border border-gray-300 p-4 text-gray-500 dark:border-gray-700 dark:text-gray-400 whitespace-nowrap"
            :title="new Date(read.read_at).toLocaleString()">
            {{ formatTime(read.read_at) }}</td>
          <td class="border border-gray-300 p-4 text-gray-500 dark:border-gray-700 dark:text-gray-400 font-mono break-all">
            {{ read.nfc_tag }}</td>
          <td class="border border-gray-300 p-4 text-gray-500 dark:border-gray-700 dark:text-gray-400">
            <span v-if="read.song">{{ read.song }}</span>
            <button v-else @click="$emit('associate', read.nfc_tag)"
              class="cursor-pointer text-indigo-400 font-semibold px-3 py-2 rounded-md hover:text-indigo-700 transition">
              Add a song
            </button>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script>
import { usePolling } from "@/composables/usePolling";
import { ref } from 'vue';

export default {
  emits: ['associate'],
  setup() {
    const reads = ref([]);

    usePolling(async () => {
      const response = await fetch('/api/v1/tags');
      reads.value = await response.json();
    }, 3000);

    // time for today's reads, date and time for older ones
    const formatTime = (iso) => {
      const d = new Date(iso);
      return d.toDateString() === new Date().toDateString()
        ? d.toLocaleTimeString()
        : d.toLocaleString();
    };

    return { reads, formatTime };
  },
};
</script>
