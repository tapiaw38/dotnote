<!-- Something about the open note that needs attention, with its actions. -->
<template>
  <div class="note-notice" role="status">
    <p><slot /></p>
    <div class="note-notice-actions"><slot name="actions" /></div>
  </div>
</template>
