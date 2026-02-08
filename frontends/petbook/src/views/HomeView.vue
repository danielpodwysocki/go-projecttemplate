<script setup lang="ts">
import PetList from "@/components/PetList.vue";
import PetSearch from "@/components/PetSearch.vue";
</script>

<template>
  <main class="home">
    <header class="hero">
      <h1 class="hero__title">Petbook</h1>
      <p class="hero__subtitle">Find your perfect companion</p>
    </header>

    <section class="section">
      <h2 class="section__heading">Find a Pet</h2>
      <PetSearch />
    </section>

    <section class="section">
      <h2 class="section__heading">All Pets</h2>
      <PetList />
    </section>
  </main>
</template>

<style scoped>
.home {
  max-width: 900px;
  margin: 0 auto;
}

.hero {
  text-align: center;
  padding: 2rem 0 3rem;
  animation: fadeInUp 0.6s ease both;
}

.hero__title {
  font-size: 3.5rem;
  font-weight: 700;
  background: var(--gradient-accent);
  background-clip: text;
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  letter-spacing: -0.02em;
  line-height: 1.1;
}

.hero__subtitle {
  margin-top: 0.75rem;
  font-size: 1.15rem;
  color: var(--color-text-muted);
  font-weight: 400;
}

.section {
  margin-bottom: 3rem;
  animation: fadeInUp 0.6s ease both;
  animation-delay: 0.15s;
}

.section__heading {
  font-size: 0.8rem;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.1em;
  color: var(--color-text-muted);
  padding-bottom: 0.75rem;
  margin-bottom: 1.25rem;
  border-bottom: 1px solid var(--color-border);
}
</style>
