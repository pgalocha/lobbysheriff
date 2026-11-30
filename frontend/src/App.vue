<script setup lang="ts">
const logo = `${import.meta.env.BASE_URL}logo-192.webp`
</script>

<template>
  <header class="site-header">
    <nav class="container nav">
      <RouterLink to="/" class="brand">
        <img :src="logo" alt="" class="brand-logo" width="48" height="48" />
        <span class="brand-text">
          <span class="brand-name">LOBBYSHERIFF</span>
          <span class="brand-tag"><span class="faceit">FACEIT</span> STATS COCKPIT</span>
        </span>
      </RouterLink>
      <div class="nav-links">
        <RouterLink to="/" class="nav-link" exact-active-class="active">Lobby</RouterLink>
      </div>
    </nav>
  </header>
  <main>
    <RouterView />
  </main>
  <footer class="container footer muted small">
    LobbySheriff · dados da FACEIT Data API · não é um produto oficial da FACEIT.
  </footer>
</template>

<style scoped>
.site-header {
  background: var(--bg-header);
  border-bottom: 1px solid var(--border);
}
.nav {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 16px 24px;
  padding-top: 12px;
  padding-bottom: 12px;
}
.brand {
  display: flex;
  align-items: center;
  gap: 12px;
  color: var(--text);
  text-decoration: none;
}
.brand-logo {
  border-radius: 50%;
  box-shadow:
    0 0 0 1px var(--blue),
    0 0 18px rgba(47, 140, 255, 0.45);
}
.brand-text {
  display: flex;
  flex-direction: column;
  line-height: 1.05;
  font-family: var(--font-display);
}
.brand-name {
  font-size: 20px;
  font-weight: 800;
  letter-spacing: 0.5px;
}
.brand-tag {
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 1.5px;
  color: var(--muted);
}
.faceit {
  color: var(--orange);
}
.nav-links {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  flex: 1 1 auto;
}
.nav-link {
  padding: 10px 14px;
  border-radius: 8px;
  color: var(--muted);
  font-weight: 500;
  text-decoration: none;
}
.nav-link:hover {
  color: var(--text);
}
.nav-link.active {
  color: var(--text);
  background: var(--surface-2);
  font-weight: 600;
}
.footer {
  padding-top: 24px;
  padding-bottom: 32px;
  border-top: 1px solid var(--border);
}
</style>
