<template>
  <div class="page">
    <!-- ================= HEADER ================= -->
    <header class="banner">
      <div class="banner-inner">
        <!-- crest: the character you play (falls back to the guild monkey) -->
        <div class="crest" :class="{ 'crest-char': activeCharForCrest }"
             :title="activeCharName ? activeCharName + ' — you are signed in as this character' : 'Munkeklubben'">
          <template v-if="activeCharForCrest">
            <span class="crest-glyph" :class="classSlug(activeCharForCrest.class)"
                  v-html="classGlyph(activeCharForCrest.class)"></span>
            <img v-if="avatarSrc(activeCharForCrest)" class="crest-img" :src="avatarSrc(activeCharForCrest)"
                 alt="" @error="$event.target.style.display = 'none'">
          </template>
          <span v-else>🐒</span>
        </div>
        <div class="titles">
          <h1>MunkeHub</h1>
          <p class="guild-line">
            <span class="guild-name">Munkeklubben</span>
            <span class="sep">•</span>
            <span v-if="guild">{{ guild.server }}</span>
            <span v-else-if="guildError" class="error">API unreachable</span>
            <span v-else class="muted">…</span>
          </p>
          <!-- signed in: say hello so it is unmistakable who you are -->
          <p v-if="activeCharName" class="hello-line">
            Hello, <b :style="{ color: activeCharRow ? classColor(activeCharRow) : 'var(--gold-bright)' }">{{ activeCharName }}</b>
            <span class="hello-sub">— the site is tailored to you</span>
          </p>
          <p v-else-if="guestMode" class="hello-line hello-guest">
            👤 Browsing as guest
          </p>
        </div>
        <div class="global-search">
          <input
            v-model="globalQuery"
            class="gs-input"
            type="search"
            placeholder="Search everything…"
            @focus="globalFocused = true"
            @blur="globalFocused = false"
          />
          <div v-if="globalFocused && globalQuery.trim()" class="gs-drop">
            <div v-if="!globalCount" class="gs-empty">No matches for “{{ globalQuery }}”.</div>
            <template v-if="globalResults.characters.length">
              <div class="gs-group">Characters</div>
              <button v-for="r in globalResults.characters" :key="'c' + r.id"
                class="gs-row" @mousedown.prevent="tab = 'roster'; globalQuery = ''">
                <span class="gs-ico">👤</span>
                <span class="gs-name">{{ r.name }}</span>
                <span class="gs-sub">{{ r.sub }}</span>
              </button>
            </template>
            <template v-if="globalResults.items.length">
              <div class="gs-group">Items</div>
              <a v-for="r in globalResults.items" :key="'i' + r.id"
                class="gs-row" :href="wowheadItem(r.id)" data-wowhead=""
                target="_blank" rel="noopener" @mousedown.prevent>
                <span class="gs-ico">📦</span>
                <span class="gs-name">{{ r.name }}</span>
                <span class="gs-sub">{{ r.sub }}</span>
              </a>
            </template>
            <template v-if="globalResults.recipes.length">
              <div class="gs-group">Recipes</div>
              <a v-for="r in globalResults.recipes" :key="'r' + r.id"
                class="gs-row" :href="'https://www.wowhead.com/forever/spell=' + r.id"
                data-wowhead="" target="_blank" rel="noopener" @mousedown.prevent>
                <span class="gs-ico">📜</span>
                <span class="gs-name">{{ r.name }}</span>
                <span class="gs-sub">{{ r.prof }}</span>
              </a>
            </template>
            <template v-if="globalResults.npcs.length">
              <div class="gs-group">NPCs / Vendors</div>
              <div v-for="(r, i) in globalResults.npcs" :key="'n' + i" class="gs-row">
                <span class="gs-ico">🧙</span>
                <span class="gs-name">{{ r.name }}</span>
                <span class="gs-sub">{{ r.sub }}</span>
              </div>
            </template>
            <template v-if="globalResults.quests.length">
              <div class="gs-group">Quests</div>
              <a v-for="r in globalResults.quests" :key="'q' + r.id"
                class="gs-row" :href="'https://www.wowhead.com/forever/quest=' + r.id"
                data-wowhead="" target="_blank" rel="noopener" @mousedown.prevent>
                <span class="gs-ico">❗</span>
                <span class="gs-name">{{ r.name }}</span>
                <span class="gs-sub">{{ r.sub }}</span>
              </a>
            </template>
          </div>
        </div>
        <button
          class="download-btn"
          :class="{ active: tab === 'guide' }"
          @click="tab = 'guide'"
        >
          📖 Setup Guide
        </button>

        <!-- who am I: pick the character you play on the site -->
        <div class="whoami" v-if="myCharacters.length">
          <select v-model="identityValue" class="whoami-select"
                  :title="guestMode ? 'Browsing as guest' : (activeCharacter ? 'Your character on this site' : 'Pick the character you play')">
            <option value="">Pick your character…</option>
            <option v-for="c in myCharacters" :key="c.name + c.realm" :value="c.name">
              {{ fullName(c) }} · {{ c.level }} {{ c.class }}
            </option>
            <option value="__guest__">👤 Guest — just browsing</option>
          </select>
        </div>

        <!-- helper health: local probe, or the state the helper pushed to the API -->
        <div v-if="helperView" class="helper-badge"
             :class="helperView.last_sync_ok ? 'ok' : 'bad'"
             :title="helperBadgeTitle">
          <span class="hb-dot"></span>
          <span class="hb-text">Helper</span>
          <span class="hb-sub">{{ helperBadgeSub }}</span>
        </div>
      </div>
      <nav class="tabs">
        <button :class="{ active: tab === 'roster' }" @click="tab = 'roster'; loadPulse()">
          Guild Roster
        </button>
        <button :class="{ active: tab === 'news' }" @click="tab = 'news'">
          Announcements
        </button>
        <button :class="{ active: tab === 'guides' }" @click="openGuides">
          Guides
        </button>
        <button :class="{ active: tab === 'quests' }" @click="tab = 'quests'; loadQuests()">
          Quests
        </button>
        <button :class="{ active: tab === 'board' }" @click="tab = 'board'">
          Guild Board
        </button>
        <button :class="{ active: tab === 'roleplay' }" @click="tab = 'roleplay'; loadRP()">
          Roleplay
        </button>
        <button :class="{ active: tab === 'ah' }" @click="tab = 'ah'">
          Auction House<span v-if="watchDealsCount" class="nav-badge">{{ watchDealsCount }}</span>
        </button>
        <button :class="{ active: tab === 'craft' }" @click="tab = 'craft'; loadCraftPlan()">
          Craft Planner
        </button>
        <button :class="{ active: tab === 'gold' }" @click="tab = 'gold'; loadGold(); startGoldLive()">
          Gold
        </button>
        <button :class="{ active: tab === 'pvp' }" @click="tab = 'pvp'; loadPvp()">
          PvP<span v-if="pvpTotals && pvpTotals.hk" class="nav-badge">{{ fmtNum(pvpTotals.hk) }}</span>
        </button>
        <button :class="{ active: tab === 'changelog' }" @click="tab = 'changelog'">
          Changelog
        </button>
      </nav>
    </header>

    <!-- ================= WHO ARE YOU? (first visit) ================= -->
    <div v-if="identityPrompt" class="id-overlay" @click.self="chooseGuest()">
      <div class="id-modal" role="dialog" aria-modal="true" aria-labelledby="id-title">
        <div class="id-crest">🐒</div>
        <h2 id="id-title" class="id-title">Welcome to MunkeHub</h2>
        <p class="id-sub">
          Which character do you play? Pick one and the whole site tailors itself
          to you — your quests, your bags, your roleplay coach and your spot in the roster.
        </p>

        <div class="id-chars">
          <button v-for="c in myCharacters" :key="c.name + c.realm"
                  class="id-char" @click="chooseIdentity(c.name)">
            <span class="id-char-avatar" :class="classSlug(c.class)">
              <img v-if="avatarSrc(c)" :src="avatarSrc(c)" alt=""
                   loading="lazy" @error="$event.target.style.display = 'none'">
              <span v-else v-html="classGlyph(c.class)"></span>
            </span>
            <span class="id-char-text">
              <b :style="{ color: classColor(c) }">{{ fullName(c) }}</b>
              <span class="id-char-meta">{{ c.level }} {{ c.race }} {{ c.class }}<template v-if="c.realm"> · {{ c.realm }}</template></span>
            </span>
            <span class="id-char-go">→</span>
          </button>
        </div>

        <p v-if="!myCharacters.length" class="muted small">
          No characters synced yet — run the helper or <code>/reload</code> in game,
          then refresh this page.
        </p>

        <div class="id-foot">
          <button class="id-guest" @click="chooseGuest()">
            👤 Just browsing — continue as guest
          </button>
          <p class="muted small id-note">
            You can change this any time from the header. Guests see the whole site,
            just without personalisation.
          </p>
        </div>
      </div>
    </div>

    <main>
      <!-- ================= ROSTER ================= -->
      <section v-show="tab === 'roster'">
        <!-- ===== YOUR CHARACTER (personalised dashboard) ===== -->
        <div v-if="activeCharName && !guestMode" class="me-panel">
          <div class="me-head">
            <span class="me-avatar" :class="classSlug(activeCharForCrest && activeCharForCrest.class)">
              <img v-if="activeCharForCrest && avatarSrc(activeCharForCrest)"
                   :src="avatarSrc(activeCharForCrest)" alt=""
                   @error="$event.target.style.display = 'none'">
              <span v-else v-html="classGlyph(activeCharForCrest && activeCharForCrest.class)"></span>
            </span>
            <div class="me-id">
              <h2 class="me-name" :style="{ color: activeCharRow ? classColor(activeCharRow) : 'var(--gold-bright)' }">
                {{ activeCharName }}
              </h2>
              <p class="me-meta" v-if="activeCharRow">{{ meMetaLine }}</p>
              <p class="me-meta" v-else-if="meDash && meDash.character">
                Level {{ meDash.character.level }} · {{ meDash.character.race }} {{ meDash.character.class }}
              </p>
            </div>
            <span class="me-online" :class="{ on: meDash && meDash.online }">
              {{ meDash && meDash.online ? '● In game now' : '○ Offline' }}
            </span>
          </div>

          <p v-if="meDashError" class="muted small me-note">{{ meDashError }}</p>
          <p v-else-if="!meDash" class="muted small me-note">Loading your character…</p>

          <template v-else>
            <!-- XP bar -->
            <div class="me-xp" v-if="meDash.quests && meDash.quests.xp_max">
              <div class="me-xp-top">
                <span>Level {{ meDash.character.level }} progress</span>
                <span class="me-xp-num">{{ fmtNum(meDash.quests.xp) }} / {{ fmtNum(meDash.quests.xp_max) }} XP · {{ meDash.quests.xp_pct }}%</span>
              </div>
              <div class="gp-bar"><div class="gp-fill" :style="{ width: meDash.quests.xp_pct + '%' }"></div></div>
            </div>

            <!-- stat tiles -->
            <div class="me-tiles">
              <div class="me-tile">
                <span class="me-tile-num">{{ fmtMoney(meDash.character.gold) }}</span>
                <span class="me-tile-label">Gold on hand</span>
              </div>
              <div class="me-tile">
                <span class="me-tile-num">{{ fmtMoney(meDash.bags.value) }}</span>
                <span class="me-tile-label">Bags worth <span class="me-tile-sub">({{ fmtNum(meDash.bags.items) }} items)</span></span>
              </div>
              <div class="me-tile">
                <span class="me-tile-num">{{ meDash.quests.complete }}/{{ meDash.quests.total }}</span>
                <span class="me-tile-label">Quests done</span>
              </div>
              <div class="me-tile">
                <span class="me-tile-num">{{ meDash.character.ilvl ? meDash.character.ilvl.toFixed(1) : '—' }}</span>
                <span class="me-tile-label">Item level</span>
              </div>
              <div class="me-tile" v-if="meDash.ledger && (meDash.ledger.income || meDash.ledger.expense)">
                <span class="me-tile-num" :class="{ 'me-pos': meDash.ledger.net >= 0, 'me-neg': meDash.ledger.net < 0 }">
                  {{ meDash.ledger.net >= 0 ? '+' : '' }}{{ fmtMoney(meDash.ledger.net) }}
                </span>
                <span class="me-tile-label">Ledger net</span>
              </div>
              <div class="me-tile" v-if="meDash.ledger && meDash.ledger.per_hour">
                <span class="me-tile-num">{{ fmtMoney(meDash.ledger.per_hour) }}</span>
                <span class="me-tile-label">Gold / hour</span>
              </div>
            </div>

            <!-- next quests + unlocks -->
            <div class="me-cols">
              <div class="me-col">
                <h3 class="me-col-title">📜 Do next</h3>
                <ul v-if="meDash.next_quests && meDash.next_quests.length" class="me-list">
                  <li v-for="q in meDash.next_quests" :key="q.id">
                    <a :href="'https://www.wowhead.com/forever/quest=' + q.id"
                       data-wowhead="" target="_blank" rel="noopener">{{ q.title }}</a>
                    <span class="me-list-lvl">Lvl {{ q.level }}</span>
                  </li>
                </ul>
                <p v-else class="muted small">No open quests synced — /reload in game.</p>
              </div>
              <div class="me-col">
                <h3 class="me-col-title">✨ Coming up</h3>
                <ul v-if="meDash.unlocks && meDash.unlocks.length" class="me-list">
                  <li v-for="(u, i) in meDash.unlocks.slice(0, 5)" :key="i">
                    <b>Lvl {{ u.level }}</b> — {{ u.spell }}
                    <span v-if="u.note" class="me-list-note">{{ u.note }}</span>
                  </li>
                </ul>
                <p v-else class="muted small">Nothing new in the next 10 levels.</p>
              </div>
            </div>

            <!-- professions + route -->
            <div class="me-foot">
              <span v-if="meDash.professions && meDash.professions.length" class="me-profs">
                <b>Professions:</b> {{ meProfLine }}
              </span>
              <span v-if="meDash.route && meDash.route.length" class="me-route">
                <b>Level here:</b> {{ meDash.route[0].zones.join(', ') }}
              </span>
            </div>
          </template>
        </div>

        <!-- dashboard cards -->
        <div class="dash" v-if="stats">
          <div class="dash-card">
            <span class="dash-num">{{ stats.characters }}</span>
            <span class="dash-label">Characters</span>
          </div>
          <div class="dash-card">
            <span class="dash-num">{{ stats.avg_level }}</span>
            <span class="dash-label">Avg level</span>
          </div>
          <div class="dash-card">
            <span class="dash-num">{{ stats.avg_ilvl }}</span>
            <span class="dash-label">Avg iLvl</span>
          </div>
          <div class="dash-card">
            <span class="dash-num">{{ fmtMoney(stats.total_gold) }}</span>
            <span class="dash-label">Guild gold</span>
          </div>
          <div class="dash-card">
            <span class="dash-num">{{ mountPct }}%</span>
            <span class="dash-label">Epic mount fund</span>
            <div class="gp-bar mount-bar"><div class="gp-fill" :style="{ width: mountPct + '%' }"></div></div>
          </div>
          <div class="dash-card">
            <span class="dash-num">{{ stats.classes.length }}</span>
            <span class="dash-label">Classes</span>
          </div>
          <div class="dash-card">
            <span class="dash-num" :class="{ 'is-online': onlineCount }">{{ onlineCount }}</span>
            <span class="dash-label">In game now</span>
          </div>
          <div class="dash-card" v-if="activity">
            <span class="dash-num">{{ activity.hours }}h</span>
            <span class="dash-label">Guild /played</span>
            <span class="dash-sub">{{ activity.mains }} main{{ activity.mains === 1 ? '' : 's' }} · {{ activity.alts }} alt{{ activity.alts === 1 ? '' : 's' }}</span>
          </div>
        </div>
        <!-- who is in game right now -->
        <div class="online-strip" v-if="onlineChars.length">
          <span class="os-label">In game now</span>
          <span v-for="c in onlineChars" :key="c.id" class="os-chip">
            <span class="avatar sm" :class="classSlug(c.class)">
              <img v-if="avatarSrc(c)" :src="avatarSrc(c)" alt=""
                   loading="lazy" @error="$event.target.style.display = 'none'">
              <span v-else v-html="classGlyph(c.class)"></span>
            </span>
            <span class="os-name" :class="classSlug(c.class)">{{ c.name }}</span>
            <span class="online-dot on">●</span>
          </span>
        </div>
        <!-- class composition chart -->
        <div class="classchart" v-if="stats && stats.classes.length">
          <div v-for="cc in stats.classes" :key="cc.class" class="cc-row">
            <span class="cc-name" :class="classSlug(cc.class)">{{ cc.class }}</span>
            <div class="cc-track">
              <div class="cc-fill"
                   :style="{ width: Math.round((cc.count / stats.classes[0].count) * 100) + '%', background: classColor({ class: cc.class }) }"></div>
            </div>
            <span class="cc-count">{{ cc.count }} · {{ Math.round((cc.count / stats.characters) * 100) }}%</span>
          </div>
        </div>

        <!-- guild pulse: what the guild has been doing lately -->
        <div class="pulse" v-if="pulse.length">
          <div class="pulse-head">
            <h2 class="pulse-title">💓 Guild pulse</h2>
            <span class="pulse-sub">latest from the guild</span>
            <span v-if="pulseNewCount" class="pulse-new" :title="pulseNewCount + ' new since your last visit'">
              {{ pulseNewCount }} new
            </span>
            <div class="pulse-filters">
              <button v-for="f in pulseFilters" :key="f.key" class="chip sm"
                      :class="{ active: pulseFilter === f.key }"
                      @click="pulseFilter = f.key">{{ f.label }}</button>
            </div>
          </div>
          <ul class="pulse-list">
            <li v-for="(p, i) in pulseShown" :key="p.kind + p.ref + i" class="pulse-item"
                :class="{ 'is-new': isPulseNew(p) }"
                :title="'Open in ' + pulseWhere(p)"
                @click="openPulse(p)">
              <span class="pulse-ico">{{ p.icon }}</span>
              <span class="pulse-body">
                <b v-if="p.actor" class="pulse-actor">{{ p.actor }}</b>
                <span class="pulse-text">{{ p.text }}</span>
                <span v-if="p.subject" class="pulse-subject">“{{ p.subject }}”</span>
              </span>
              <span class="pulse-when">{{ fmtAgo(p.at) }}</span>
            </li>
          </ul>
          <p v-if="!pulseShown.length" class="muted small pulse-empty">
            Nothing in this filter yet.
          </p>
        </div>

        <div class="panel">
          <h2 class="panel-title">Characters <span class="hint">— click a row to expand</span></h2>
          <div class="roster-tools" v-if="characters && characters.length">
            <input v-model.trim="rosterQuery" class="rt-search" type="search"
                   placeholder="Search name, class, race, spec…" aria-label="Search roster">
            <select v-model="rosterClass" class="ah-select" aria-label="Filter by class">
              <option value="">All classes</option>
              <option v-for="cc in (stats ? stats.classes : [])" :key="cc.class" :value="cc.class">
                {{ cc.class }}
              </option>
            </select>
            <button class="chip" :class="{ active: rosterOnlineOnly }"
                    @click="rosterOnlineOnly = !rosterOnlineOnly">● Online only</button>
            <button class="chip" @click="copyRoster">{{ copiedRoster ? '✓ Copied!' : 'Copy roster' }}</button>
            <span class="rt-count">{{ rosterRows.length }}/{{ characters.length }} shown</span>
          </div>
          <p v-if="charError" class="error">Could not load the roster.</p>
          <p v-else-if="!characters" class="muted">Loading…</p>
          <p v-else-if="characters.length === 0" class="muted">
            No characters synced yet — run the MunkeHub helper in-game.
          </p>
          <p v-else-if="!rosterRows.length" class="muted">No characters match your filters.</p>
          <table v-else class="roster">
            <thead>
              <tr>
                <th v-for="col in rosterCols" :key="col.key"
                    :class="{ sorted: sortKey === col.key }"
                    @click="sortBy(col.key)">
                  {{ col.label }}<span class="sort-arrow">{{ sortKey === col.key ? (sortDir > 0 ? '▲' : '▼') : '' }}</span>
                </th>
              </tr>
            </thead>
            <tbody>
              <template v-for="c in rosterRows" :key="c.id">
                <tr class="clickable" :class="{ 'is-me': !guestMode && c.name === activeCharacter }" @click="toggleRow(c.id)">
                  <td data-label="Character">
                    <span class="chevron" :class="{ open: openRow === c.id }">▸</span>
                    <span class="avatar" :class="[classSlug(c.class), { online: isOnline(c.name) }]">
                      <img v-if="avatarSrc(c)" :src="avatarSrc(c)" alt=""
                           loading="lazy" @error="$event.target.style.display = 'none'">
                      <span v-else v-html="classGlyph(c.class)"></span>
                    </span>
                    <span class="char-name" :class="classSlug(c.class)">
                      <span class="online-dot" :class="{ on: isOnline(c.name) }"
                            :title="isOnline(c.name) ? 'In game now' : 'Offline'">●</span>{{ fullName(c) }}
                      <span v-if="!guestMode && c.name === activeCharacter" class="me-badge" title="This is you">you</span>
                    </span>
                    <span class="realm">{{ c.realm }}</span>
                  </td>
                  <td data-label="Race">{{ c.race }}</td>
                  <td data-label="Class" :class="classSlug(c.class)">
                    {{ c.class }}
                  </td>
                  <td data-label="Lvl" class="lvl">
                    {{ c.level }}
                    <div class="lvl-bar" title="Progress to 60">
                      <div class="lvl-fill" :style="{ width: Math.min(100, Math.round((c.level / 60) * 100)) + '%' }"></div>
                    </div>
                  </td>
                  <td data-label="iLvl">
                    <span v-if="ilvlRanks[c.id]" class="medal">{{ ilvlRanks[c.id] }}</span>{{ Math.round(c.ilvl) }}
                  </td>
                  <td data-label="Gold" class="nowrap ah-gold">{{ c.gold > 0 ? fmtMoney(c.gold) : '—' }}</td>
                  <td data-label="Profs" class="profs-cell">
                    <template v-if="profChips(c).length">
                      <span v-for="p in profChips(c)" :key="p.name" class="prof-chip">{{ p.name }} {{ p.level }}</span>
                    </template>
                    <span v-else class="muted">—</span>
                  </td>
                  <td data-label="Updated" class="when">
                    <span v-if="isStale(c)" class="stale" :title="'Last synced ' + formatDate(c.updated_at)">⚠️ {{ fmtAgo(c.updated_at) }}</span>
                    <template v-else>{{ formatDate(c.updated_at) }}</template>
                  </td>
                </tr>
                <tr v-if="openRow === c.id" class="detail-row">
                  <td colspan="8">
                    <div class="detail-panel">
                      <!-- armory-style hero -->
                      <div class="armory-hero">
                        <div class="ah-left">
                          <img v-if="avatarSrc(c)" class="ah-avatar" :src="avatarSrc(c)" alt=""
                               loading="lazy" @error="$event.target.style.display = 'none'">
                          <div>
                            <p class="ah-meta">
                              Level {{ c.level }} · {{ c.race }} · {{ c.class }}
                            </p>
                            <h3 class="ah-name">{{ fullName(c) }}</h3>
                            <p class="ah-sub">
                              {{ c.realm }}
                              <span v-if="c.spec" class="ah-spec">{{ c.spec }}</span>
                            </p>
                          </div>
                        </div>
                        <div class="ah-stats">
                          <div class="ah-stat">
                            <b>{{ gearscore(c) }}</b>
                            <span>Gearscore</span>
                          </div>
                          <div class="ah-stat">
                            <b>{{ Math.round(c.ilvl) }}</b>
                            <span>Item level</span>
                          </div>
                        </div>
                      </div>
                      <div class="detail-core">
                        <div class="detail-item">
                          <span class="detail-k">Status</span>
                          <span class="detail-v">
                            <span class="online-dot" :class="{ on: isOnline(c.name) }">●</span>
                            {{ isOnline(c.name) ? 'In game now' : 'Offline' }}
                          </span>
                        </div>
                        <div class="detail-item">
                          <span class="detail-k">Zone</span>
                          <span class="detail-v">{{ c.zone || '—' }}</span>
                        </div>
                        <div class="detail-item">
                          <span class="detail-k">Played</span>
                          <span class="detail-v">{{ formatPlayed(c) }}</span>
                        </div>
                        <div class="detail-item">
                          <span class="detail-k">Gold</span>
                          <span class="detail-v">
                            {{ c.gold > 0 ? fmtMoney(c.gold) : '—' }}
                            <span v-if="c.gold > 0 && goldShare(c)" class="muted"> · {{ goldShare(c) }}% of guild</span>
                          </span>
                        </div>
                      </div>
                      <!-- Character / Talents sub-tabs (armory style) -->
                      <div class="sheet-tabs">
                        <button :class="{ active: sheetTab[c.id] !== 'talents' }"
                                @click="setSheetTab(c, 'char')">Character</button>
                        <button :class="{ active: sheetTab[c.id] === 'talents' }"
                                @click="setSheetTab(c, 'talents')">Talents</button>
                      </div>
                      <template v-if="sheetTab[c.id] !== 'talents'">
                      <div v-if="parseGear(c).length" class="paperdoll">
                        <div class="pd-col pd-left">
                          <div v-for="g in pdSlots(c, PD_LEFT)" :key="g.slot"
                               class="gear-slot" :class="['q' + g.q, { empty: !g.id }]"
                               :title="g.id ? null : g.slot">
                            <a v-if="g.id" class="gear-link" :href="wowheadUrl(g)"
                               data-wowhead="" target="_blank" rel="noopener" @click.stop>
                              <img class="gear-icon" :src="'/api/v1/icon/' + (g.fid || g.id)" alt=""
                                   loading="lazy" @error="iconFallback($event, g)">
                              <span v-if="g.ilvl" class="gear-badge">{{ g.ilvl }}</span>
                            </a>
                          </div>
                        </div>
                        <div class="pd-center">
                          <div v-if="viewerActive(c)" :id="'mv-' + c.id" class="pd-mv"
                               :class="{ loading: viewerState[c.id] === 'loading' }"></div>
                          <img v-else-if="renderSrc(c)" class="pd-render" :src="renderSrc(c)" alt=""
                               loading="lazy" @error="markRenderFail(c)">
                          <template v-else>
                            <img v-if="avatarSrc(c)" class="pd-avatar" :src="avatarSrc(c)" alt=""
                                 loading="lazy" @error="$event.target.style.display = 'none'">
                            <span v-else class="pd-avatar pd-glyph" v-html="classGlyph(c.class)"></span>
                          </template>
                        </div>
                        <div class="pd-col pd-right">
                          <div v-for="g in pdSlots(c, PD_RIGHT)" :key="g.slot"
                               class="gear-slot" :class="['q' + g.q, { empty: !g.id }]"
                               :title="g.id ? null : g.slot">
                            <a v-if="g.id" class="gear-link" :href="wowheadUrl(g)"
                               data-wowhead="" target="_blank" rel="noopener" @click.stop>
                              <img class="gear-icon" :src="'/api/v1/icon/' + (g.fid || g.id)" alt=""
                                   loading="lazy" @error="iconFallback($event, g)">
                              <span v-if="g.ilvl" class="gear-badge">{{ g.ilvl }}</span>
                            </a>
                          </div>
                        </div>
                        <div class="pd-bottom">
                          <div v-for="g in pdSlots(c, PD_BOTTOM)" :key="g.slot"
                               class="gear-slot" :class="['q' + g.q, { empty: !g.id }]"
                               :title="g.id ? null : g.slot">
                            <a v-if="g.id" class="gear-link" :href="wowheadUrl(g)"
                               data-wowhead="" target="_blank" rel="noopener" @click.stop>
                              <img class="gear-icon" :src="'/api/v1/icon/' + (g.fid || g.id)" alt=""
                                   loading="lazy" @error="iconFallback($event, g)">
                              <span v-if="g.ilvl" class="gear-badge">{{ g.ilvl }}</span>
                            </a>
                          </div>
                        </div>
                      </div>
                      <p v-else class="muted small">
                        No gear detail yet — /reload in game, then the helper uploads it.
                      </p>
                      </template>
                      <!-- Talent trees (same look as armorywowforever.com) -->
                      <div v-else class="talents-pane">
                        <p v-if="talentState(c) === 'loading'" class="muted small">Loading talents…</p>
                        <p v-else-if="talentState(c) === 'error'" class="error small">Could not load talents.</p>
                        <p v-else-if="talentState(c) === 'empty'" class="muted small">
                          No talent data for this character yet.
                        </p>
                        <div v-else class="trees">
                          <div v-for="t in talentLayout(c)" :key="t.id" class="tree">
                            <h3>{{ t.name }} <span>{{ treePoints(c, t) }}</span></h3>
                            <div class="tal-grid" :style="gridStyle(t)">
                              <i v-for="(ln, i) in connectorLinks(t)" :key="'ln' + i"
                                 class="link" :style="ln"></i>
                              <a v-for="n in t.talents" :key="n.id" class="tal"
                                 :class="talentClass(c, t, n)" :style="talentPos(n)"
                                 :href="talentUrl(n)" data-wowhead=""
                                 target="_blank" rel="noopener" @click.stop>
                                <img :src="talentIcon(n)" alt="" loading="lazy"
                                     @error="$event.target.style.display = 'none'">
                                <span v-if="talentRank(c, t, n) > 0" class="rk">
                                  {{ talentRank(c, t, n) }}/{{ n.ranks.length }}
                                </span>
                              </a>
                            </div>
                          </div>
                        </div>
                      </div>
                    </div>
                  </td>
                </tr>
              </template>
            </tbody>
          </table>
        </div>
      </section>

      <!-- ================= GUIDES ================= -->
      <section v-show="tab === 'guides'">
        <div class="panel guides-panel">
          <h2 class="panel-title">Profession Guides <span class="hint">— WoW: Forever</span></h2>
          <div class="guides-layout">
            <!-- profession rail (sticky on wide screens) -->
            <nav class="guides-rail">
              <button v-for="g in guides" :key="g.id" class="rail-item"
                      :class="{ active: guideSel === g.id }"
                      @click="selectGuide(g.id)">
                <img class="rail-icon" :src="'/api/v1/icon/' + g.icon" alt=""
                     loading="lazy" @error="$event.target.style.display = 'none'">
                <span class="rail-name">{{ g.name }}</span>
                <span v-if="guidePct(g)" class="rail-pct">{{ guidePct(g) }}%</span>
              </button>
            </nav>

            <!-- guide content -->
            <div class="guides-content">
              <div v-for="g in visibleGuides" :key="g.id" class="guide">
                <div class="guide-head">
                  <img class="guide-icon" :src="'/api/v1/icon/' + g.icon" alt=""
                       loading="lazy" @error="$event.target.style.display = 'none'">
                  <div class="guide-headtext">
                    <h3 class="guide-title">{{ g.name }} 1-300</h3>
                    <p class="guide-blurb">{{ g.blurb }}</p>
                  </div>
                  <!-- progress tracker -->
                  <div v-if="guideTiers(g).length" class="guide-progress">
                    <div class="gp-bar"><div class="gp-fill" :style="{ width: guidePct(g) + '%' }"></div></div>
                    <span class="gp-label">{{ guidePct(g) }}% done</span>
                  </div>
                </div>

                <!-- guild crafters: who can help with this profession -->
                <div v-if="guideCrafters(g).length" class="guide-crafters">
                  <span class="gc-label">In the guild:</span>
                  <span v-for="(c, ci) in guideCrafters(g)" :key="c.id" class="gc-name">
                    <span v-if="ci">, </span>
                    <b :style="{ color: classColor(c) }">{{ fullName(c) }}</b>
                  </span>
                </div>

                <!-- your skill level (addon-synced) + remaining cost -->
                <div v-if="guideSkill" class="skill-banner">
                  <span class="sb-label">{{ guideSkill.name }} is at</span>
                  <b class="sb-level">{{ guideSkill.level }}/300</b>
                  <div class="gp-bar sb-bar">
                    <div class="gp-fill" :style="{ width: Math.min(100, Math.round(guideSkill.level / 3)) + '%' }"></div>
                  </div>
                  <span v-if="buyCart && guideSkill.level < 300" class="sb-cost">
                    to 300: ~{{ fmtMoney(buyCart.remaining) }}
                  </span>
                </div>

                <!-- ranks (only some guides have them) -->
                <details v-if="g.ranks && g.ranks.length" class="gsec" open>
                  <summary class="guide-h4">Training & Ranks</summary>
                  <table class="guide-table">
                    <thead>
                      <tr><th>Rank</th><th>Skill range</th><th>Skill needed</th><th>Level</th></tr>
                    </thead>
                    <tbody>
                      <tr v-for="r in g.ranks" :key="r.rank">
                        <td>{{ r.rank }}</td><td>{{ r.range }}</td>
                        <td>{{ r.skill }}</td><td>{{ r.level }}</td>
                      </tr>
                    </tbody>
                  </table>
                </details>

                <!-- shopping list: live prices + tier totals + bag marks -->
                <details v-if="g.shopping && g.shopping.length" class="gsec" open>
                  <summary class="guide-h4">Shopping List</summary>
                  <div class="shop-grid">
                    <div v-for="s in g.shopping" :key="s.range" class="shop-card">
                      <div class="shop-cardhead">
                        <label class="tier-check" :title="'Mark ' + s.range + ' as done'">
                          <input type="checkbox" :checked="isTierDone(g, s.range)"
                                 @change="toggleTier(g, s.range)">
                          <span>{{ s.range }}</span>
                        </label>
                        <span v-if="tierTotal(s).sum" class="shop-total">
                          ~{{ fmtMoney(tierTotal(s).sum) }}
                          <span v-if="tierTotal(s).missing" class="shop-miss">+{{ tierTotal(s).missing }} unpriced</span>
                        </span>
                      </div>
                      <ul class="shop-list">
                        <li v-for="(it, i) in s.items" :key="i">
                          <b>{{ it.qty }}×</b>
                          <a v-if="it.id" :href="wowheadItem(it.id)" data-wowhead="" target="_blank" rel="noopener">{{ it.name }}</a>
                          <span v-else>{{ it.name }}</span>
                          <span v-if="it.id && priceOf(it.id)" class="shop-price">
                            {{ fmtMoney(priceOf(it.id).min) }}
                            <span v-if="dealPct(it.id)" class="ah-dealbadge">−{{ dealPct(it.id) }}%</span>
                          </span>
                          <span v-if="haveFull(it)" class="shop-have" title="Already in our bags">✓ have</span>
                          <button v-if="it.id" class="link-btn" :title="'Price details for ' + it.name"
                                  @click.stop="openItem(it.id, it.name)">📈</button>
                        </li>
                      </ul>
                    </div>
                  </div>
                </details>

                <!-- buy list cart: aggregated, minus bags, copyable -->
                <details v-if="buyCart && buyCart.rows.length" class="gsec" open>
                  <summary class="guide-h4">Buy List <span class="hint">— what to actually buy</span></summary>
                  <div class="cart-head">
                    <span>Total: <b class="ah-gold">{{ fmtMoney(buyCart.total) }}</b>
                      <span v-if="buyCart.missing" class="shop-miss">+{{ buyCart.missing }} unpriced</span>
                    </span>
                    <button class="chip" @click="copyCart">📋 Copy list</button>
                  </div>
                  <table class="guide-table">
                    <thead>
                      <tr><th>Item</th><th class="num">Need</th><th class="num">In bags</th><th class="num">Price</th><th class="num">Cost</th></tr>
                    </thead>
                    <tbody>
                      <tr v-for="r in buyCart.rows" :key="r.id">
                        <td>
                          <a :href="wowheadItem(r.id)" data-wowhead="" target="_blank" rel="noopener">{{ r.name }}</a>
                          <button class="link-btn" @click.stop="openItem(r.id, r.name)">📈</button>
                        </td>
                        <td class="num nowrap">{{ r.need > 0 ? r.need : '—' }}</td>
                        <td class="num nowrap" :class="{ 'shop-have-cell': r.have > 0 }">{{ r.have || '—' }}</td>
                        <td class="num nowrap">{{ r.priced ? fmtMoney(r.price || 0) : '—' }}</td>
                        <td class="num nowrap ah-gold">{{ r.need > 0 && r.priced ? fmtMoney(r.cost) : '—' }}</td>
                      </tr>
                    </tbody>
                  </table>
                </details>

                <!-- recipe list: learned vs still to learn, searchable -->
                <details v-if="recipeList(g).length" class="gsec" open>
                  <summary class="guide-h4">📖 Recipes
                    <span class="hint">— {{ recipeKnownCount(g) }}/{{ recipeList(g).length }} learned</span>
                  </summary>
                  <div class="recipe-bar">
                    <input v-model="recipeQuery" class="recipe-search" type="search"
                           placeholder="Search recipe, reagent, NPC, zone…" aria-label="Search recipes">
                    <div class="recipe-filters">
                      <button class="chip" :class="{ active: recipeFilter === 'all' }"
                              @click="recipeFilter = 'all'">All {{ recipeList(g).length }}</button>
                      <button class="chip" :class="{ active: recipeFilter === 'known' }"
                              @click="recipeFilter = 'known'">✓ {{ recipeKnownCount(g) }}</button>
                      <button class="chip" :class="{ active: recipeFilter === 'missing' }"
                              @click="recipeFilter = 'missing'">✗ {{ recipeList(g).length - recipeKnownCount(g) }}</button>
                    </div>
                  </div>
                  <p v-if="learnedLoading" class="step-note">Loading your recipes…</p>
                  <p v-else-if="learnedIds === null" class="step-note">
                    No recipe sync yet — /reload in game, then restart the helper.
                  </p>
                  <p v-if="!recipeRows(g).length" class="step-note">No recipes match “{{ recipeQuery }}”.</p>
                  <table v-else class="guide-table recipe-table">
                    <thead>
                      <tr><th>Recipe</th><th class="num">Skill</th><th>Source</th><th>Where to learn</th></tr>
                    </thead>
                    <tbody>
                      <tr v-for="r in recipeRows(g)" :key="r.id" :class="{ 'recipe-known': r.known }">
                        <td>
                          <span class="recipe-state" :title="r.known ? 'Learned' : 'Not learned yet'">{{ r.known ? '✓' : '✗' }}</span>
                          <a v-if="r.id" :href="'https://www.wowhead.com/forever/spell=' + r.id"
                             data-wowhead="" target="_blank" rel="noopener">{{ r.n }}</a>
                          <span v-else>{{ r.n }}</span>
                          <span v-if="r.it" class="recipe-teach">
                            · from
                            <a :href="wowheadItem(r.it)" data-wowhead="" target="_blank" rel="noopener">item</a>
                          </span>
                        </td>
                        <td class="num nowrap">{{ r.s || '—' }}</td>
                        <td class="nowrap">
                          <span v-for="(s, si) in r.src" :key="si" class="recipe-src">{{ si ? ' · ' : '' }}{{ s }}</span>
                          <span v-if="!r.src.length" class="hint">—</span>
                        </td>
                        <td>
                          <span v-for="(w, wi) in r.where" :key="wi" class="recipe-where">{{ wi ? ' · ' : '' }}{{ w }}</span>
                          <span v-if="!r.where.length" class="hint">{{ r.src.includes('Trainer') ? 'any profession trainer' : '—' }}</span>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </details>

                <!-- leveling steps (crafting professions) -->
                <details v-if="g.steps && g.steps.length" class="gsec" open>
                  <summary class="guide-h4">Leveling Route</summary>
                  <div v-for="st in g.steps" :key="st.range" class="step">
                    <div class="step-head">
                      <label class="tier-check" :title="'Mark ' + st.range + ' as done'">
                        <input type="checkbox" :checked="isTierDone(g, st.range)"
                               @change="toggleTier(g, st.range)">
                        <span>{{ st.range }}</span>
                      </label>
                    </div>
                    <p v-if="st.note" class="step-note">{{ st.note }}</p>
                    <table class="guide-table">
                      <thead>
                        <tr><th>Skill</th><th>Qty</th><th>Craft</th><th>Reagents</th></tr>
                      </thead>
                      <tbody>
                        <tr v-for="(row, ri) in st.rows" :key="ri">
                          <td class="nowrap">{{ row.skill }}</td>
                          <td class="nowrap">{{ row.qty }}</td>
                          <td>
                            <a v-if="row.craft.id" :href="wowheadLink(row.craft)" data-wowhead="" target="_blank" rel="noopener">{{ row.craft.name }}</a>
                            <span v-else>{{ row.craft.name }}</span>
                          </td>
                          <td>
                            <span v-for="(rg, i) in row.reagents" :key="i">
                              <span v-if="i"> · </span>
                              <b v-if="rg.qty">{{ rg.qty }}×</b>
                              <a v-if="rg.id" :href="wowheadItem(rg.id)" data-wowhead="" target="_blank" rel="noopener">{{ rg.name }}</a>
                              <span v-else>{{ rg.name }}</span>
                              <span v-if="rg.id && priceOf(rg.id)" class="shop-price">
                                {{ fmtMoney(priceOf(rg.id).min) }}
                                <span v-if="dealPct(rg.id)" class="ah-dealbadge">−{{ dealPct(rg.id) }}%</span>
                              </span>
                              <span v-if="haveFull(rg)" class="shop-have" title="Already in our bags">✓</span>
                            </span>
                          </td>
                        </tr>
                      </tbody>
                    </table>
                  </div>
                </details>

                <!-- gathering route (mining/herbalism/skinning/fishing) -->
                <details v-if="g.gathering && g.gathering.length" class="gsec" open>
                  <summary class="guide-h4">Leveling Route</summary>
                  <div v-for="st in g.gathering" :key="st.range" class="step">
                    <div class="step-head">
                      <label class="tier-check" :title="'Mark ' + st.range + ' as done'">
                        <input type="checkbox" :checked="isTierDone(g, st.range)"
                               @change="toggleTier(g, st.range)">
                        <span>{{ st.range }}</span>
                      </label>
                    </div>
                    <p v-if="st.note" class="step-note">{{ st.note }}</p>
                    <table v-if="st.zones && st.zones.length" class="guide-table">
                      <tbody>
                        <tr v-for="(z, zi) in st.zones" :key="zi">
                          <td v-for="(cell, ci) in z" :key="ci" :class="{ nowrap: ci === 0 }">{{ cell }}</td>
                        </tr>
                      </tbody>
                    </table>
                  </div>
                </details>

                <!-- notable items -->
                <details v-if="g.items && g.items.length" class="gsec" open>
                  <summary class="guide-h4">Worth Knowing</summary>
                  <ul class="guide-notes">
                    <li v-for="it in g.items" :key="it.id">
                      <a :href="wowheadItem(it.id)" data-wowhead="" target="_blank" rel="noopener">{{ it.name }}</a>
                      — {{ it.note }}
                      <span v-if="priceOf(it.id)" class="shop-price">{{ fmtMoney(priceOf(it.id).min) }}</span>
                    </li>
                  </ul>
                </details>

                <!-- trainers: generic sections (new shape) -->
                <details v-if="g.trainers && g.trainers.sections" class="gsec" open>
                  <summary class="guide-h4">Trainers</summary>
                  <div v-for="(sec, si) in g.trainers.sections" :key="si" class="trainer-sec">
                    <h5 v-if="sec.title" class="trainer-h5">{{ sec.title }}</h5>
                    <p v-for="(n, ni) in sec.notes" :key="'n' + ni" class="step-note">{{ n }}</p>
                    <ul v-if="sec.lines.length" class="trainer-lines">
                      <li v-for="(l, li) in sec.lines" :key="li">{{ l }}</li>
                    </ul>
                    <table v-if="sec.rows.length" class="guide-table">
                      <tbody>
                        <tr v-for="(r, ri) in sec.rows" :key="ri">
                          <td v-for="(cell, ci) in r" :key="ci" :class="{ nowrap: ci === 0 }">{{ cell }}</td>
                        </tr>
                      </tbody>
                    </table>
                  </div>
                </details>
                <!-- trainers: old shape (cooking) -->
                <details v-else class="gsec" open>
                  <summary class="guide-h4">Trainers</summary>
                  <div class="trainer-cols">
                    <div>
                      <h5 class="trainer-h5">Alliance — Apprentice / Journeyman</h5>
                      <table class="guide-table">
                        <tbody>
                          <tr v-for="t in g.trainers.alliance.basic" :key="t.name">
                            <td>{{ t.name }}</td><td>{{ t.zone }}</td><td class="nowrap coords">{{ t.coords }}</td>
                          </tr>
                        </tbody>
                      </table>
                      <h5 class="trainer-h5">Alliance — Expert (book vendor)</h5>
                      <table class="guide-table">
                        <tbody>
                          <tr v-for="t in g.trainers.alliance.expert" :key="t.name">
                            <td>{{ t.name }}</td><td>{{ t.zone }}</td><td class="nowrap coords">{{ t.coords }}</td>
                          </tr>
                        </tbody>
                      </table>
                    </div>
                    <div>
                      <h5 class="trainer-h5">Horde — Apprentice / Journeyman</h5>
                      <table class="guide-table">
                        <tbody>
                          <tr v-for="t in g.trainers.horde.basic" :key="t.name">
                            <td>{{ t.name }}</td><td>{{ t.zone }}</td><td class="nowrap coords">{{ t.coords }}</td>
                          </tr>
                        </tbody>
                      </table>
                      <h5 class="trainer-h5">Horde — Expert (book vendor)</h5>
                      <table class="guide-table">
                        <tbody>
                          <tr v-for="t in g.trainers.horde.expert" :key="t.name">
                            <td>{{ t.name }}</td><td>{{ t.zone }}</td><td class="nowrap coords">{{ t.coords }}</td>
                          </tr>
                        </tbody>
                      </table>
                    </div>
                  </div>
                  <h5 class="trainer-h5">Artisan (quest — both factions)</h5>
                  <table class="guide-table">
                    <tbody>
                      <tr v-for="t in g.trainers.artisan" :key="t.name">
                        <td>{{ t.name }}</td><td>{{ t.zone }}</td><td class="nowrap coords">{{ t.coords }}</td>
                      </tr>
                    </tbody>
                  </table>
                </details>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- ================= QUESTS ================= -->
      <section v-show="tab === 'quests'">
        <div class="panel">
          <h2 class="panel-title">Quest Helper <span class="hint">— AI advice from your quest log</span></h2>

          <div class="roster-tools" v-if="characters && characters.length">
            <select v-model="questName" class="ah-select" @change="loadQuests()" aria-label="Character">
              <option v-for="c in characters" :key="c.id" :value="c.name">{{ fullName(c) }}</option>
            </select>
            <button class="chip" :disabled="questAdviceLoading"
                    @click="loadQuestAdvice(true)">
              {{ questAdviceLoading ? 'Thinking…' : '↻ Ask AI' }}
            </button>
            <span class="rt-count" v-if="quests">
              Level {{ quests.level }} · {{ quests.quests.length }} quest{{ quests.quests.length === 1 ? '' : 's' }} in log
            </span>
          </div>

          <p v-if="questError" class="error">{{ questError }}</p>

          <!-- AI advice -->
          <div v-if="questAdvice" class="quest-advice">
            <p class="qa-summary">{{ questAdvice.summary }}</p>
            <div v-if="questAdvice.next" class="qa-next">
              <span class="qa-label">Do next</span>
              <b class="qa-next-title">{{ questAdvice.next.quest }}</b>
              <span class="qa-why">{{ questAdvice.next.why }}</span>
            </div>
            <div class="qa-cols">
              <div v-if="questAdvice.turn_in.length" class="qa-col qa-turnin">
                <h4>✅ Turn in now</h4>
                <div v-for="t in questAdvice.turn_in" :key="t.quest" class="qa-item">
                  <b>{{ t.quest }}</b><span>{{ t.why }}</span>
                </div>
              </div>
              <div v-if="questAdvice.do_now.length" class="qa-col">
                <h4>⚔️ Do now</h4>
                <div v-for="t in questAdvice.do_now" :key="t.quest" class="qa-item">
                  <b>{{ t.quest }}</b><span>{{ t.why }}</span>
                </div>
              </div>
              <div v-if="questAdvice.avoid.length" class="qa-col qa-avoid">
                <h4>⛔ Avoid</h4>
                <div v-for="t in questAdvice.avoid" :key="t.quest" class="qa-item">
                  <b>{{ t.quest }}</b><span>{{ t.why }}</span>
                </div>
              </div>
              <div v-if="questAdvice.drop && questAdvice.drop.length" class="qa-col qa-drop">
                <h4>✋ Safe to drop</h4>
                <div v-for="t in questAdvice.drop" :key="t.quest" class="qa-item">
                  <b>{{ t.quest }}</b><span>{{ t.why }}</span>
                </div>
              </div>
            </div>
          </div>
          <p v-else-if="questAdviceError" class="error">{{ questAdviceError }}</p>

          <!-- level-up ETA: XP math from the addon's xp/xp_max + quest rewards -->
          <div v-if="etaInfo" class="eta-card">
            <div class="eta-main">
              <span class="eta-num">{{ fmtNum(etaInfo.remaining) }}</span>
              <span class="eta-label">XP to level {{ quests.level + 1 }}</span>
            </div>
            <div class="eta-facts">
              <span>≈ {{ etaInfo.questsNeeded }} quest{{ etaInfo.questsNeeded === 1 ? '' : 's' }} like the ones in your log</span>
              <span>≈ {{ etaInfo.hours }}h of questing (rough pace)</span>
              <span class="muted">{{ fmtNum(etaInfo.logXp) }} XP sitting in doable quests right now</span>
            </div>
          </div>

          <!-- leveling talents: facts from method.gg class guides -->
          <div v-if="quests && quests.talent && quests.talent.hint" class="talent-card">
            <h3 class="quest-h3">🎯 Talents for level {{ quests.level }}</h3>
            <p class="talent-spec">{{ quests.talent.spec }}</p>
            <p class="talent-hint">{{ quests.talent.hint }}</p>
            <p class="route-src">Talent facts from method.gg class guides (see guides.md) — names and levels only.</p>
          </div>

          <!-- coming up: unlocks in the next 10 levels (method.gg facts) -->
          <div v-if="quests && quests.unlocks && quests.unlocks.length" class="unlock-card">
            <h3 class="quest-h3">📜 Coming up</h3>
            <div v-for="(u, ui) in quests.unlocks" :key="ui" class="unlock-row">
              <span class="route-lvl">{{ u.level }}</span>
              <span class="unlock-spell">{{ u.spell }}</span>
              <span v-if="u.note" class="unlock-note">{{ u.note }}</span>
            </div>
            <p class="route-src">Unlock facts from method.gg class guides (see guides.md) — levels and spell names only.</p>
          </div>

          <!-- where to go: leveling route for this level (Tier 2) -->
          <div v-if="levelRoute && levelRoute.length" class="route-card">
            <h3 class="quest-h3">🗺 Where to go next</h3>
            <div v-for="(b, bi) in levelRoute" :key="bi" class="route-row">
              <span class="route-lvl">{{ b.min }}–{{ b.max }}</span>
              <div class="route-body">
                <span class="route-zones">{{ b.zones.join(' · ') }}</span>
                <span v-if="b.dungeons && b.dungeons.length" class="route-dungeons">
                  🏰 {{ b.dungeons.join(' · ') }}
                </span>
                <span v-if="b.note" class="route-note">{{ b.note }}</span>
              </div>
            </div>
            <p class="route-src">Route facts from community leveling guides (see guides.md) — zones only, no copied text.</p>
          </div>

          <!-- quest log -->
          <template v-if="quests && quests.quests.length">
            <div class="ql-head">
              <h3 class="quest-h3">Quest log</h3>
              <button class="chip" @click="questSort = questSort === 'smart' ? 'log' : 'smart'">
                {{ questSort === 'smart' ? '↕ Smart order' : '↕ Log order' }}
              </button>
            </div>
            <div v-for="q in sortedQuests" :key="q.id" class="quest-card"
                 :class="{ complete: q.complete, failed: q.failed }">
              <div class="qc-head">
                <span class="qc-level" :class="questDiff(q)">{{ q.level }}</span>
                <b class="qc-title">{{ q.title }}</b>
                <span v-if="isNewQuest(q)" class="qc-new">NEW</span>
                <span v-if="q.tag" class="qc-tag">{{ q.tag }}</span>
                <span v-if="isDungeonQuest(q)" class="qc-dungeon">🏰 dungeon</span>
                <span v-if="q.complete" class="qc-done">✓ ready to turn in</span>
                <span v-else-if="q.failed" class="qc-failed">failed</span>
                <button v-if="isDungeonQuest(q) && !q.complete" class="link-btn qc-lfm"
                        :disabled="!postToken || lfmPosted === q.id"
                        :title="postToken ? 'Post an LFM on the Guild Board' : 'Set your member token on the Board tab first'"
                        @click="postLfm(q)">
                  {{ lfmPosted === q.id ? '✓ Posted' : lfmFailed === q.id ? '✗ check token' : '📣 Post LFM' }}
                </button>
              </div>
              <div v-if="isDungeonQuest(q)" class="qc-group">
                <template v-if="groupMates(q).length">
                  <span class="qc-group-label">👥 In range:</span>
                  <span v-for="m in groupMates(q)" :key="m.name" class="qc-mate"
                        :class="{ on: isOnline(m.name) }">
                    {{ isOnline(m.name) ? '●' : '○' }} {{ m.name }} <i>{{ m.level }}</i>
                  </span>
                </template>
                <span v-else class="qc-group-none">👥 nobody in the guild is near this level — post an LFM</span>
              </div>
              <!-- who else has this quest in their own log -->
              <div v-if="questPartners(q).length" class="qc-group">
                <span class="qc-group-label">🤝 also on this quest:</span>
                <span v-for="n in questPartners(q)" :key="n" class="qc-mate"
                      :class="{ on: isOnline(n) }">
                  {{ isOnline(n) ? '●' : '○' }} {{ n }}
                </span>
              </div>
              <!-- live LFM post for this quest: who signed up + join/leave -->
              <div v-if="lfmFor(q)" class="qc-group">
                <span class="qc-group-label">📣 LFM:</span>
                <span v-if="lfmRoster(lfmFor(q)).length" class="qc-mate on">
                  {{ lfmRoster(lfmFor(q)).join(', ') }}
                </span>
                <span v-else class="qc-mate">nobody signed up yet</span>
                <button v-if="postToken && rsvpName" class="link-btn qc-lfm"
                        :disabled="lfmJoinState === lfmFor(q).id"
                        @click="toggleLfm(q, lfmFor(q))">
                  {{ lfmRoster(lfmFor(q)).includes(rsvpName) ? '✓ You\'re in — leave' : 'Join' }}
                </button>
              </div>
              <div v-if="q.objectives && q.objectives.length" class="qc-objs">
                <div v-for="(o, oi) in q.objectives" :key="oi" class="qc-obj"
                     :class="{ done: o.done }">
                  <span class="qc-obj-text">{{ o.done ? '✓' : '•' }} {{ o.text }}</span>
                  <span class="qc-obj-count">{{ o.have }}/{{ o.need }}</span>
                  <span v-if="bagHave(q, o) > 0" class="qc-bag">🎒 {{ bagHave(q, o) }} in bags</span>
                  <div class="qc-bar"><div class="qc-fill" :style="{ width: objPct(o) + '%' }"></div></div>
                </div>
              </div>
            </div>
          </template>
          <p v-else-if="!questError" class="muted">
            No quest log synced yet — /reload in game, then the helper uploads it.
          </p>
        </div>
      </section>

      <!-- ================= AUCTION HOUSE ================= -->
      <section v-show="tab === 'ah'">
        <div class="panel">
          <h2 class="panel-title">
            Auction House <span class="hint">— Horde · RPPVP · EU</span>
          </h2>

          <p v-if="ahError" class="error">Could not load auction data.</p>
          <p v-else-if="!ahSummary" class="muted">Loading auction data…</p>

          <template v-else>
            <!-- market overview -->
            <div class="dash ah-dash">
              <div class="dash-card">
                <span class="dash-num">{{ fmtNum(ahSummary.listing_count) }}</span>
                <span class="dash-label">Listings</span>
              </div>
              <div class="dash-card">
                <span class="dash-num">{{ fmtNum(ahSummary.items) }}</span>
                <span class="dash-label">Items</span>
              </div>
              <div class="dash-card">
                <span class="dash-num">{{ fmtNum(ahSummary.confirmed_24h) }}</span>
                <span class="dash-label">Sold, 24 h</span>
              </div>
              <div class="dash-card">
                <span class="dash-num ah-money">{{ fmtMoney(ahSummary.confirmed_value_24h) }}</span>
                <span class="dash-label">Sales value, 24 h</span>
              </div>
            </div>

            <!-- MunkeHub AI advisor -->
            <div class="ah-advisor">
              <div class="ah-adv-head">
                <h3>🐒 MunkeHub AI</h3>
                <button class="chip" :disabled="ahAdviceLoading"
                        @click="loadAdvice(true)">
                  {{ ahAdviceLoading ? "Thinking…" : "↻ Refresh advice" }}
                </button>
              </div>
              <p v-if="ahAdviceError" class="error">{{ ahAdviceError }}</p>
              <p v-else-if="!ahAdvice" class="muted">Asking the AI…</p>
              <template v-else>
                <p class="ah-adv-summary">{{ ahAdvice.summary }}</p>
                <div class="ah-adv-cols">
                  <div class="ah-adv-col">
                    <h4>💰 Sell</h4>
                    <ul><li v-for="(r, i) in ahAdvice.sell" :key="i">
                      <b>{{ r.item }}</b> — {{ r.why }}</li></ul>
                  </div>
                  <div class="ah-adv-col">
                    <h4>⛏ Farm</h4>
                    <ul><li v-for="(r, i) in ahAdvice.farm" :key="i">
                      <b>{{ r.item }}</b> — {{ r.why }}</li></ul>
                  </div>
                  <div class="ah-adv-col">
                    <h4>🚫 Avoid</h4>
                    <ul><li v-for="(r, i) in ahAdvice.avoid" :key="i">
                      <b>{{ r.item }}</b> — {{ r.why }}</li></ul>
                  </div>
                </div>
                <p class="ah-adv-mount">🐎 {{ ahAdvice.mount }}</p>
                <p v-if="guildProfs.length" class="ah-adv-profs">
                  Guild professions: {{ guildProfs.join(" · ") }}
                </p>
              </template>
            </div>

            <!-- section selector -->
            <div class="guide-chips">
              <button v-for="s in ahSections" :key="s.id" class="chip"
                      :class="{ active: ahTab === s.id }"
                      @click="selectAhSection(s.id)">{{ s.name }}</button>
            </div>

            <!-- ---------- Deals ---------- -->
            <div v-if="ahTab === 'deals'" class="guide">
              <details class="gsec" open>
                <summary class="guide-h4">
                  Deals right now — {{ ahDeals ? ahDeals.all : 0 }} items at least 20% under the 7-day price
                </summary>
                <p class="ah-note">
                  Buy low, sell high. Prices are per item at the cheapest listing.
                  <span v-if="ahDeals && ahDeals.captured_at">Scanned {{ fmtAgo(ahDeals.captured_at) }}.</span>
                </p>
                <table class="guide-table">
                  <thead>
                    <tr>
                      <th>Item</th><th class="num">Now</th><th class="num">Usual (7d)</th>
                      <th class="num">Under</th><th class="num">7-day trend</th><th class="num">Sold 24h</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="d in ahDealRows" :key="d.item_id">
                      <td class="ah-item">
                        <button class="star" :class="{ on: watchSet.has(d.item_id) }"
                                :title="watchSet.has(d.item_id) ? 'Remove from watchlist' : 'Add to watchlist'"
                                @click="toggleWatch(d.item_id)">★</button>
                        <img :src="d.icon" alt="" loading="lazy" @error="$event.target.style.display='none'">
                        <a :href="wowheadItem(d.item_id)" data-wowhead="" target="_blank" rel="noopener">{{ d.name }}</a>
                        <button class="link-btn" title="Price details" @click.stop="openItem(d.item_id, d.name)">📈</button>
                      </td>
                      <td class="num nowrap">{{ fmtMoney(d.minimum_ask_copper) }}
                        <span v-if="d.suspicious" class="ah-warn" :title="d.note">⚠️</span></td>
                      <td class="num nowrap muted">{{ fmtMoney(d.usual_copper) }}</td>
                      <td class="num ah-under">−{{ Math.round(d.discount * 100) }}%</td>
                      <td class="num ah-sparkcell">
                        <svg class="spark" viewBox="0 0 60 18" preserveAspectRatio="none" aria-hidden="true">
                          <polyline :points="sparkPath(ahHist[d.item_id])" />
                        </svg>
                      </td>
                      <td class="num">{{ fmtNum(d.possible_24h) }}</td>
                    </tr>
                  </tbody>
                </table>
              </details>
            </div>

            <!-- ---------- Best to sell ---------- -->
            <div v-if="ahTab === 'sell'" class="guide">
              <details class="gsec" open>
                <summary class="guide-h4">Best to sell right now</summary>
                <p class="ah-note">
                  What actually moved on our auction house — sorted by gold earned.
                  <span class="ah-days">
                    <button class="chip" :class="{ active: ahSalesDays === '1' }"
                            @click="loadSales('1')">24 hours</button>
                    <button class="chip" :class="{ active: ahSalesDays === '7' }"
                            @click="loadSales('7')">7 days</button>
                  </span>
                </p>
                <table class="guide-table">
                  <thead>
                    <tr>
                      <th>Item</th><th class="num">Sold</th><th class="num">Earned</th>
                      <th class="num">Avg price</th><th class="num">Cheapest now</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="s in ahSalesItems" :key="s.item_id">
                      <td class="ah-item">
                        <img :src="s.icon" alt="" loading="lazy" @error="$event.target.style.display='none'">
                        <a :href="wowheadItem(s.item_id)" data-wowhead="" target="_blank" rel="noopener">{{ s.name }}</a>
                      </td>
                      <td class="num">{{ fmtNum(s.confirmed) }}</td>
                      <td class="num nowrap ah-gold">{{ fmtMoney(s.confirmed_value) }}
                        <span v-if="s.suspicious" class="ah-warn" title="average price is skewed by a high listing">⚠️</span></td>
                      <td class="num nowrap muted">{{ fmtMoney(s.average_ask_copper) }}</td>
                      <td class="num nowrap">{{ fmtMoney(s.minimum_ask_copper) }}</td>
                    </tr>
                  </tbody>
                </table>
              </details>
            </div>

            <!-- ---------- Listings ---------- -->
            <div v-if="ahTab === 'listings'" class="guide">
              <details class="gsec" open>
                <summary class="guide-h4">
                  Listings — {{ ahListings && ahListings.query
                    ? fmtNum(ahListings.total) + ' matches'
                    : fmtNum(ahSummary.items) + ' items for sale' }}
                </summary>
                <p class="ah-note">
                  <input v-model="ahQuery" class="ah-search" type="search"
                         placeholder="Search items…" @input="searchListings">
                  <button class="chip" :class="{ active: ahOnlyOurs }"
                          :disabled="!ourSubclasses.size"
                          :title="ourSubclasses.size ? 'Show only what our professions farm' : 'No professions synced yet (addon /reload)'"
                          @click="ahOnlyOurs = !ahOnlyOurs">Only ours</button>
                  <span v-if="ahListings && ahListings.query">
                    {{ fmtNum(ahListings.total) }} matches for “{{ ahListings.query }}”.
                  </span>
                </p>
                <table class="guide-table">
                  <thead>
                    <tr>
                      <th>Item</th><th class="num">For sale</th><th class="num">Cheapest</th>
                      <th class="num">Avg price</th><th class="num">7-day trend</th><th class="num">Sold 24h</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="i in ahListingRows" :key="i.id">
                      <td class="ah-item">
                        <button class="star" :class="{ on: watchSet.has(i.id) }"
                                :title="watchSet.has(i.id) ? 'Remove from watchlist' : 'Add to watchlist'"
                                @click="toggleWatch(i.id)">★</button>
                        <img :src="i.icon" alt="" loading="lazy" @error="$event.target.style.display='none'">
                        <a :href="wowheadItem(i.id)" data-wowhead="" target="_blank" rel="noopener">{{ i.name }}</a>
                        <button class="link-btn" title="Price details" @click.stop="openItem(i.id, i.name)">📈</button>
                        <span class="ah-sub">{{ i.class_name }}<template v-if="i.subclass"> · {{ i.subclass }}</template></span>
                      </td>
                      <td class="num">{{ fmtNum(i.units) }} <span class="muted">({{ fmtNum(i.listings) }})</span></td>
                      <td class="num nowrap" :class="{ 'ah-below': i.below_vendor }">{{ fmtMoney(i.min_copper) }}</td>
                      <td class="num nowrap muted">{{ fmtMoney(i.avg_copper) }}
                        <span v-if="i.suspicious" class="ah-warn" title="average is skewed — someone listed far too high">⚠️</span></td>
                      <td class="num ah-sparkcell">
                        <svg class="spark" viewBox="0 0 60 18" preserveAspectRatio="none" aria-hidden="true">
                          <polyline :points="sparkPath(ahHist[i.id])" />
                        </svg>
                      </td>
                      <td class="num">{{ fmtNum(i.sold_24h) }}</td>
                    </tr>
                  </tbody>
                </table>
                <p v-if="ahListings && !ahListings.query"
                   class="ah-note muted">
                  Showing the hottest {{ ahListings.items.length }} of {{ fmtNum(ahListings.total) }} tracked items —
                  search above to find anything else.
                </p>
              </details>
            </div>

            <!-- ---------- Farming ---------- -->
            <div v-if="ahTab === 'farm'" class="guide">
              <details class="gsec" open>
                <summary class="guide-h4">
                  Farm this — ranked by daily market value
                </summary>
                <p class="ah-note">
                  Raw materials matching the guild's professions
                  <template v-if="ahFarmProfs.length">({{ ahFarmProfs.join(", ") }})</template>.
                  Market/day = cheapest price × sold in 24h.
                </p>
                <p v-if="!ahFarm.length" class="muted">Nothing farmable cached yet.</p>
                <table v-else class="guide-table">
                  <thead>
                    <tr>
                      <th>Item</th><th class="num">Cheapest</th><th class="num">Sold 24h</th>
                      <th class="num">Market/day</th><th>Where</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="f in ahFarm" :key="f.item_id">
                      <td class="ah-item">
                        <button class="star" :class="{ on: watchSet.has(f.item_id) }"
                                :title="watchSet.has(f.item_id) ? 'Remove from watchlist' : 'Add to watchlist'"
                                @click="toggleWatch(f.item_id)">★</button>
                        <img :src="f.icon" alt="" loading="lazy" @error="$event.target.style.display='none'">
                        <a :href="wowheadItem(f.item_id)" data-wowhead="" target="_blank" rel="noopener">{{ f.name }}</a>
                        <span class="ah-sub">{{ f.subclass }}</span>
                      </td>
                      <td class="num nowrap">{{ fmtMoney(f.min_copper) }}</td>
                      <td class="num">{{ fmtNum(f.sold_24h) }}</td>
                      <td class="num nowrap ah-gold">{{ fmtMoney(f.market_day) }}</td>
                      <td class="ah-where">{{ farmZones(f.subclass) }}</td>
                    </tr>
                  </tbody>
                </table>
              </details>
            </div>

            <!-- ---------- My bags ---------- -->
            <div v-if="ahTab === 'bags'" class="guide">
              <details class="gsec" open>
                <summary class="guide-h4">
                  My bags — gold sitting idle
                </summary>
                <p class="ah-note">
                  <select v-model="ahBagsName" class="ah-select" @change="loadBags">
                    <option v-for="c in characters" :key="c.id" :value="c.name">{{ fullName(c) }}</option>
                  </select>
                  <span v-if="ahBags">Total value: <b class="ah-gold">{{ fmtMoney(ahBags.total) }}</b>
                    · scanned {{ fmtAgo(ahBags.updated_at) }}</span>
                </p>
                <p v-if="ahBagsError" class="muted">{{ ahBagsError }}</p>
                <table v-else-if="ahBags" class="guide-table">
                  <thead>
                    <tr>
                      <th>Item</th><th class="num">Count</th>
                      <th class="num">Cheapest</th><th class="num">Worth</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="b in ahBags.items" :key="b.item_id">
                      <td class="ah-item">
                        <img v-if="b.icon" :src="b.icon" alt="" loading="lazy" @error="$event.target.style.display='none'">
                        <a v-if="b.tracked" :href="wowheadItem(b.item_id)" data-wowhead="" target="_blank" rel="noopener">{{ b.name }}</a>
                        <span v-else class="muted">{{ b.name }} <span class="ah-sub">(no price)</span></span>
                      </td>
                      <td class="num">{{ fmtNum(b.count) }}</td>
                      <td class="num nowrap">{{ b.tracked ? fmtMoney(b.min_copper) : "—" }}</td>
                      <td class="num nowrap" :class="b.tracked ? 'ah-gold' : 'muted'">
                        {{ b.tracked ? fmtMoney(b.value) : "—" }}
                      </td>
                    </tr>
                  </tbody>
                </table>
                <p v-else class="muted">Loading…</p>
              </details>
            </div>

            <!-- ---------- Money makers ---------- -->
            <div v-if="ahTab === 'money'" class="guide">
              <details class="gsec" open>
                <summary class="guide-h4">
                  Flipping — buy low now, resell at the usual price
                </summary>
                <p class="ah-note">
                  Ranked by expected daily profit (margin × sold in 24h), after
                  the auction house cut. ⚠️ rows lean on the 7-day baseline —
                  double-check before buying big.
                </p>
                <p v-if="!ahFlips.length" class="muted">No safe flips right now.</p>
                <table v-else class="guide-table">
                  <thead>
                    <tr>
                      <th>Item</th><th class="num">Buy now</th><th class="num">Resell at</th>
                      <th class="num">Profit each</th><th class="num">/day</th><th class="num">Sold 24h</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="f in ahFlips" :key="f.item_id">
                      <td class="ah-item">
                        <button class="star" :class="{ on: watchSet.has(f.item_id) }"
                                :title="watchSet.has(f.item_id) ? 'Remove from watchlist' : 'Add to watchlist'"
                                @click="toggleWatch(f.item_id)">★</button>
                        <img :src="f.icon" alt="" loading="lazy" @error="$event.target.style.display='none'">
                        <a :href="wowheadItem(f.item_id)" data-wowhead="" target="_blank" rel="noopener">{{ f.name }}</a>
                        <span class="ah-sub">−{{ Math.round(f.discount * 100) }}%</span>
                      </td>
                      <td class="num nowrap">{{ fmtMoney(f.buy_copper) }}</td>
                      <td class="num nowrap muted">{{ fmtMoney(f.sell_copper) }}</td>
                      <td class="num nowrap ah-gold">{{ fmtMoney(f.profit_each) }}</td>
                      <td class="num nowrap ah-gold">{{ fmtMoney(f.daily_profit) }}</td>
                      <td class="num">{{ fmtNum(f.sold_24h) }}</td>
                    </tr>
                  </tbody>
                </table>
              </details>

              <details class="gsec" open>
                <summary class="guide-h4">
                  Vendor snipes — guaranteed profit, no auctioning
                </summary>
                <p class="ah-note">
                  Cheapest listing is below what a vendor pays: buy → sell to a
                  vendor → instant gold.
                </p>
                <p v-if="!ahSnipes.length" class="muted">Nothing under vendor price right now.</p>
                <table v-else class="guide-table">
                  <thead>
                    <tr>
                      <th>Item</th><th class="num">Buy now</th><th class="num">Vendor pays</th>
                      <th class="num">Profit each</th><th class="num">All ({{ fmtNum(ahSnipesUnits) }} units)</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="s in ahSnipes" :key="s.item_id">
                      <td class="ah-item">
                        <img :src="s.icon" alt="" loading="lazy" @error="$event.target.style.display='none'">
                        <a :href="wowheadItem(s.item_id)" data-wowhead="" target="_blank" rel="noopener">{{ s.name }}</a>
                      </td>
                      <td class="num nowrap">{{ fmtMoney(s.buy_copper) }}</td>
                      <td class="num nowrap muted">{{ fmtMoney(s.vendor_copper) }}</td>
                      <td class="num nowrap ah-gold">{{ fmtMoney(s.profit_each) }}</td>
                      <td class="num nowrap ah-gold">{{ fmtMoney(s.total_profit) }}</td>
                    </tr>
                  </tbody>
                </table>
              </details>
            </div>

            <!-- ---------- Watchlist ---------- -->
            <div v-if="ahTab === 'watch'" class="guide">
              <details class="gsec" open>
                <summary class="guide-h4">
                  Watchlist — {{ ahWatch.length }} item{{ ahWatch.length === 1 ? "" : "s" }}
                </summary>
                <p class="ah-note">
                  Star items in Deals or Listings to track them here. The trend
                  shows the cheapest price over the last 7 days — a spike means
                  someone listed far too high.
                </p>
                <p v-if="!ahWatch.length" class="muted">
                  Nothing watched yet — click ★ on any item.
                </p>
                <table v-else class="guide-table">
                  <thead>
                    <tr>
                      <th>Item</th><th class="num">Cheapest now</th><th class="num">Avg</th>
                      <th class="num">7-day trend</th><th class="num">Sold 24h</th><th></th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="w in ahWatch" :key="w.item_id">
                      <td class="ah-item">
                        <img :src="w.icon" alt="" loading="lazy" @error="$event.target.style.display='none'">
                        <a :href="wowheadItem(w.item_id)" data-wowhead="" target="_blank" rel="noopener">{{ w.name }}</a>
                        <button class="link-btn" title="Price details" @click.stop="openItem(w.item_id, w.name)">📈</button>
                        <span v-if="w.in_deals" class="ah-dealbadge">−{{ Math.round(w.discount * 100) }}%</span>
                      </td>
                      <td class="num nowrap">{{ fmtMoney(w.min_copper) }}
                        <span v-if="w.suspicious" class="ah-warn" title="average is skewed — someone listed far too high">⚠️</span></td>
                      <td class="num nowrap muted">{{ fmtMoney(w.avg_copper) }}</td>
                      <td class="num ah-sparkcell">
                        <svg class="spark" viewBox="0 0 60 18" preserveAspectRatio="none" aria-hidden="true">
                          <polyline :points="sparkPath(w.points)" />
                        </svg>
                      </td>
                      <td class="num">{{ fmtNum(w.sold_24h) }}</td>
                      <td class="num">
                        <button class="star on" title="Remove from watchlist"
                                @click="toggleWatch(w.item_id)">★</button>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </details>
            </div>

            <!-- ---------- Crafting ---------- -->
            <div v-if="ahTab === 'crafting'" class="guide">
              <div class="guide-chips">
                <button v-for="p in ahCraftChipProfs" :key="p.id" class="chip"
                        :class="{ active: ahCraftProf === String(p.id) }"
                        @click="loadCrafting(String(p.id))">{{ p.name }}</button>
              </div>
              <details class="gsec" open>
                <summary class="guide-h4">
                  Crafting profits — {{ ahCraft ? ahCraft.total : 0 }} recipes
                </summary>
                <p class="ah-note">
                  Profit = cheapest sell price minus reagent cost, per craft.
                  <span class="ah-days">
                    <button class="chip" :class="{ active: ahCraftSort === 'profit' }"
                            @click="setCraftSort('profit')">By profit</button>
                    <button class="chip" :class="{ active: ahCraftSort === 'roi' }"
                            @click="setCraftSort('roi')">By demand × profit</button>
                    <button class="chip" :class="{ active: ahOnlyOurs }"
                            :disabled="!guildProfs.length"
                            :title="guildProfs.length ? 'Show only our professions' : 'No professions synced yet (addon /reload)'"
                            @click="ahOnlyOurs = !ahOnlyOurs">Only ours</button>
                  </span>
                </p>
                <table class="guide-table">
                  <thead>
                    <tr>
                      <th>Recipe</th><th class="num">Reagents</th><th class="num">Sells for</th>
                      <th class="num">Profit</th><th class="num">Sold 24h</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="r in ahCraftRows" :key="r.id">
                      <td class="ah-item">
                        <img :src="r.icon" alt="" loading="lazy" @error="$event.target.style.display='none'">
                        <a :href="wowheadItem(r.id)" data-wowhead="" target="_blank" rel="noopener">{{ r.name }}</a>
                      </td>
                      <td class="num nowrap muted">{{ fmtMoney(r.cost_copper) }}</td>
                      <td class="num nowrap">{{ fmtMoney(r.minimum_ask_copper) }}</td>
                      <td class="num nowrap ah-gold">{{ fmtMoney(r.profit_copper) }}</td>
                      <td class="num">{{ fmtNum(r.possible_24h) }}</td>
                    </tr>
                  </tbody>
                </table>
              </details>
            </div>

            <p class="ah-credit">
              Data from
              <a href="https://blackwater.exchange/m/eu/15/124" target="_blank" rel="noopener">Blackwater Exchange</a>
              (scanned hourly, kept 29 days) · cached on MunkeHub
              <span v-if="ahStatus && ahStatus.last_poll"> · last refresh {{ fmtAgo(ahStatus.last_poll) }}</span>
            </p>
          </template>
        </div>
      </section>

      <!-- ================= CRAFT PLANNER ================= -->
      <section v-show="tab === 'craft'">
        <div class="panel">
          <h2 class="panel-title">Craft Planner</h2>
          <p class="muted">
            Every recipe in a profession, priced from the live auction house —
            reagent cost, sale price, the auction house cut and what you keep.
            Your Legacy talents are folded into the maths.
          </p>

          <div class="guide-chips">
            <button v-for="p in craftProfs" :key="p.id" class="chip"
                    :class="{ active: craftProf === String(p.id) }"
                    @click="loadCraftPlan(String(p.id))">{{ p.name }}</button>
          </div>

          <p v-if="craftError" class="error">{{ craftError }}</p>
          <p v-else-if="!craftLoaded" class="muted">Loading recipe profits…</p>
          <p v-else-if="!craftPlan" class="muted">
            No prices for this profession yet — the auction poller fills them within the hour.
          </p>
          <template v-else>
            <details class="gsec" open>
              <summary class="guide-h4">
                Profits — {{ craftPlan.rows.length }} recipes
                <span v-if="craftPlan.skill"> · your skill {{ craftPlan.skill }}/300</span>
              </summary>
              <p class="ah-note">
                Profit = sale × (1 − {{ Math.round((craftPlan.auction_cut || 0.05) * 100) }}% cut)
                <span v-if="craftPlan.yield_bonus"> × (1 + {{ Math.round(craftPlan.yield_bonus * 100) }}% extra output)</span>
                − reagents<span v-if="craftPlan.refund"> × (1 − {{ Math.round(craftPlan.refund * 100) }}% refund)</span>.
                <span class="ah-days">
                  <button class="chip" :class="{ active: craftSort === 'profit' }"
                          @click="setCraftSort('profit')">By profit</button>
                  <button class="chip" :class="{ active: craftSort === 'margin' }"
                          @click="setCraftSort('margin')">By margin</button>
                  <button class="chip" :class="{ active: craftSort === 'demand' }"
                          @click="setCraftSort('demand')">By demand × profit</button>
                  <button class="chip" :class="{ active: craftFilter === '' }"
                          @click="setCraftFilter('')">All</button>
                  <button class="chip" :class="{ active: craftFilter === 'known' }"
                          @click="setCraftFilter('known')">✓ Known</button>
                  <button class="chip" :class="{ active: craftFilter === 'missing' }"
                          @click="setCraftFilter('missing')">✗ Left to learn</button>
                </span>
              </p>
              <p v-if="craftNotice" class="ok">{{ craftNotice }}</p>
              <p v-if="!craftPlan.rows.length" class="muted">
                No recipes match this filter.
                <span v-if="craftFilter">Your learned recipes may not be synced yet — /reload in game.</span>
              </p>
              <table v-else class="guide-table">
                <thead>
                  <tr>
                    <th>Recipe</th><th class="num">Skill</th><th class="num">Reagents</th>
                    <th class="num">Sells for</th><th class="num">Cut</th>
                    <th class="num">Profit</th><th class="num">Margin</th><th class="num">Sold 24h</th><th></th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="r in craftPlan.rows" :key="r.spell_id">
                    <td class="ah-item">
                      <span v-if="r.learned" class="craft-known" title="You know this recipe">✓</span>
                      <span v-else class="craft-unknown" title="Not learned yet">✗</span>
                      <img :src="r.icon" alt="" loading="lazy" @error="$event.target.style.display='none'">
                      <a :href="wowheadSpell(r.spell_id)" data-wowhead="" target="_blank" rel="noopener">{{ r.name }}</a>
                    </td>
                    <td class="num nowrap muted">{{ r.learn }}</td>
                    <td class="num nowrap muted">{{ fmtMoney(r.cost_copper) }}</td>
                    <td class="num nowrap">{{ fmtMoney(r.sale_copper) }}</td>
                    <td class="num nowrap muted">−{{ fmtMoney(r.cut_copper) }}</td>
                    <td class="num nowrap ah-gold">{{ fmtMoney(r.profit_copper) }}</td>
                    <td class="num nowrap" :class="r.margin < 0 ? 'ah-below' : ''">{{ Math.round(r.margin * 100) }}%</td>
                    <td class="num">{{ fmtNum(r.sold_24h) }}</td>
                    <td><button class="link-btn" title="Queue reagents on the Gold buy list"
                                @click="craftToBuy(r)">🛒</button></td>
                  </tr>
                </tbody>
              </table>
            </details>

            <details class="gsec">
              <summary class="guide-h4">Legacy talents in the sums</summary>
              <p class="ah-note">
                Your Legacy talent ranks are part of the numbers.
                <span v-if="!craftTalents || !craftTalents.length">Loading…</span>
                <span v-else-if="!craftTalents.some(t => t.rank > 0)">
                  No ranks synced yet — set them in game (Legacy panel) and /reload.
                </span>
              </p>
              <table v-if="craftTalents && craftTalents.length" class="guide-table">
                <thead>
                  <tr><th>Talent</th><th class="num">Rank</th><th>Effect</th></tr>
                </thead>
                <tbody>
                  <tr v-for="t in craftTalents" :key="t.key">
                    <td>{{ t.name }} <span v-if="t.rank > 0" class="ah-gold">({{ t.rank }}/{{ t.max_rank }})</span></td>
                    <td class="num nowrap">{{ t.rank }}/{{ t.max_rank }}</td>
                    <td class="muted">{{ t.note }}</td>
                  </tr>
                </tbody>
              </table>
            </details>
          </template>

          <p class="ah-credit">
            Prices from
            <a href="https://blackwater.exchange/m/eu/15/124" target="_blank" rel="noopener">Blackwater Exchange</a>
            · cached on MunkeHub
            <span v-if="ahStatus && ahStatus.last_poll"> · last refresh {{ fmtAgo(ahStatus.last_poll) }}</span>
          </p>
        </div>
      </section>

      <!-- ================= GOLD ================= -->
      <section v-show="tab === 'gold'">
        <div class="panel">
          <h2 class="panel-title">Gold</h2>
          <p class="muted">
            Buy low, sell high — with prices from the in-game scan (minutes old)
            instead of the hourly snapshot. Scan with <code>/mh scan</code> or the
            button in the auction house window.
          </p>

          <!-- connection health: API · helper · in-game AH -->
          <div class="gold-health" v-if="goldHealth">
            <span class="gh-title">Connection</span>
            <span class="gh-item" :class="goldHealth.api ? 'ok' : 'bad'">
              <span class="gh-dot"></span>MunkeHub
            </span>
            <span class="gh-item" :class="goldHealth.helper ? 'ok' : 'bad'">
              <span class="gh-dot"></span>Helper
            </span>
            <span class="gh-item"
                  :class="goldHealth.ah ? 'ok' : (goldHealth.ah_window_open ? 'warn' : 'bad')"
                  :title="goldHealth.ah ? 'live in-game poll is fresh'
                    : goldHealth.ah_window_open ? 'AH open — waiting for the first live poll'
                    : 'auction house is closed in game'">
              <span class="gh-dot"></span>In-game AH
            </span>
            <span class="gh-hint" v-if="goldHealth.ah">live · {{ fmtAgo(goldHealth.poll_age_seconds ? new Date(Date.now() - goldHealth.poll_age_seconds * 1000).toISOString() : '') }}</span>
            <span class="gh-hint" v-else-if="goldHealth.ah_window_open">AH open — waiting for live prices…</span>
            <span class="gh-hint" v-else>open the AH in game for live prices</span>
          </div>

          <div class="gold-scan" v-if="goldScan">
            <span class="gs-dot" :class="{ live: goldScan.age_seconds >= 0 && goldScan.age_seconds < 900 }"></span>
            <span v-if="goldScan.items">
              Last scan: <b>{{ fmtNum(goldScan.items) }}</b> listings ·
              {{ goldScan.age_seconds >= 0 ? fmtAgo(goldScan.scanned_at) : 'never' }}
            </span>
            <span v-else class="muted">No scan yet — run /mh scan in game.</span>
            <span v-if="goldScanWait" class="gs-wait">next scan in <b>{{ goldScanWaitText }}</b></span>
            <button class="chip" @click="loadGold(true)">Refresh</button>
          </div>

          <!-- net worth: gold + bags + queued buys -->
          <div class="gold-totals" v-if="goldNetWorth">
            <span>Gold <b class="ah-gold">{{ fmtMoney(goldNetWorth.gold) }}</b></span>
            <span>Bags <b>{{ fmtMoney(goldNetWorth.bags_value) }}</b>
              <span class="muted">({{ fmtNum(goldNetWorth.bags_items) }} items)</span></span>
            <span>Queued <b>{{ fmtMoney(goldNetWorth.buy_cost) }}</b></span>
            <span>Total <b class="ah-gold">{{ fmtMoney(goldNetWorth.total) }}</b></span>
          </div>

          <div class="guide-chips gold-chips">
            <button v-for="s in goldSections" :key="s.id" class="chip"
                    :class="{ active: goldTab === s.id }"
                    @click="goldTab = s.id">{{ s.name }}</button>
          </div>

          <!-- LIVE FLIPS -->
          <template v-if="goldTab === 'flips'">
            <details class="gsec" open>
              <summary class="guide-h4">Live flips — priced from your scan</summary>
              <p class="ah-note">
                Buy at the cheapest listing, sell at the current cheapest ask.
                Profit is after the {{ Math.round((goldCut || 0.05) * 100) }}% auction cut.
                <span v-if="goldFlipsLive" class="ah-gold">● Live — repricing every ~60s from your in-game poll.</span>
                <span v-else class="muted">○ Not live yet — open the auction house in game to poll live prices.</span>
              </p>
              <div class="gold-add">
                <label class="gs-check">
                  <input type="checkbox" v-model="goldDemandOnly"> Only items sold in 24h
                </label>
                <input class="ah-search gold-num" v-model.number="goldMinProfit"
                       placeholder="Min profit (gold)">
                <span class="muted">{{ goldFlipRows.length }} shown</span>
              </div>
              <p v-if="goldError" class="error">{{ goldError }}</p>
              <p v-else-if="!goldFlipRows.length" class="muted">
                No profitable flips match right now.
              </p>
              <table v-else class="guide-table">
                <thead>
                  <tr><th>Item</th><th class="num">Buy now</th><th class="num">Sells for</th>
                  <th class="num">Profit</th><th class="num">Margin</th><th class="num">Sold 24h</th><th></th></tr>
                </thead>
                <tbody>
                  <tr v-for="f in goldFlipRows" :key="f.item_id">
                    <td class="ah-item">
                      <button class="star" :class="{ on: watchSet.has(f.item_id) }"
                              @click="toggleWatch(f.item_id)">★</button>
                      <img :src="f.icon" alt="" loading="lazy" @error="$event.target.style.display='none'">
                      <a :href="wowheadItem(f.item_id)" data-wowhead="" target="_blank" rel="noopener">{{ f.name }}</a>
                      <span v-if="f.source === 'live'" class="gs-live-dot" title="live from in-game poll"></span>
                    </td>
                    <td class="num nowrap">{{ fmtMoney(f.buy_copper) }}</td>
                    <td class="num nowrap muted">{{ fmtMoney(f.sell_copper) }}</td>
                    <td class="num nowrap ah-gold">{{ fmtMoney(f.profit_each) }}</td>
                    <td class="num nowrap">{{ Math.round(f.margin * 100) }}%</td>
                    <td class="num">{{ fmtNum(f.sold_24h) }}</td>
                    <td><button class="link-btn" title="Add to buy list" @click="goldBuyAdd(f.item_id, 1)">+</button></td>
                  </tr>
                </tbody>
              </table>
            </details>
          </template>

          <!-- MOVERS -->
          <template v-else-if="goldTab === 'movers'">
            <details class="gsec" open>
              <summary class="guide-h4">Movers — biggest drops since the last scan</summary>
              <p class="ah-note">
                Items whose cheapest ask fell most between your last two scans.
                This is the real flip signal — a big drop on a high-volume item
                is money. <span v-if="goldMoverInfo">{{ goldMoverInfo }}</span>
              </p>
              <p v-if="!goldMovers.length" class="muted">
                Nothing dropped yet — you need two scans at least 15 minutes apart.
              </p>
              <table v-else class="guide-table">
                <thead>
                  <tr><th>Item</th><th class="num">Was</th><th class="num">Now</th>
                  <th class="num">Drop</th><th class="num">Sold 24h</th><th></th></tr>
                </thead>
                <tbody>
                  <tr v-for="m in goldMovers" :key="m.item_id">
                    <td class="ah-item">
                      <img :src="m.icon" alt="" loading="lazy" @error="$event.target.style.display='none'">
                      <a :href="wowheadItem(m.item_id)" data-wowhead="" target="_blank" rel="noopener">{{ m.name }}</a>
                    </td>
                    <td class="num nowrap muted">{{ fmtMoney(m.was_copper) }}</td>
                    <td class="num nowrap">{{ fmtMoney(m.now_copper) }}</td>
                    <td class="num nowrap ah-below">−{{ m.drop_pct.toFixed(1) }}%</td>
                    <td class="num">{{ fmtNum(m.sold_24h) }}</td>
                    <td><button class="link-btn" title="Add to buy list" @click="goldBuyAdd(m.item_id, 1)">+</button></td>
                  </tr>
                </tbody>
              </table>
            </details>
          </template>

          <!-- ALERTS -->
          <template v-else-if="goldTab === 'alerts'">
            <details class="gsec" open>
              <summary class="guide-h4">Price alerts — ping when it drops</summary>
              <p class="ah-note">
                Set a target price. The row turns green when the cheapest
                listing (scan first, then the hourly snapshot) hits it.
              </p>
              <div class="gold-add">
                <input class="ah-search" v-model="goldAlertItem" placeholder="Item name (from the tables)">
                <input class="ah-search gold-num" v-model="goldAlertTarget" placeholder="Target gold">
                <button class="chip" @click="goldAlertAdd">Add alert</button>
              </div>
              <p v-if="!goldAlerts.length" class="muted">No alerts yet.</p>
              <table v-else class="guide-table">
                <thead>
                  <tr><th>Item</th><th class="num">Target</th><th class="num">Now</th><th>Status</th><th></th></tr>
                </thead>
                <tbody>
                  <tr v-for="a in goldAlerts" :key="a.item_id" :class="{ 'gold-hit': a.hit }">
                    <td class="ah-item">
                      <img :src="a.icon" alt="" loading="lazy" @error="$event.target.style.display='none'">
                      <a :href="wowheadItem(a.item_id)" data-wowhead="" target="_blank" rel="noopener">{{ a.name }}</a>
                    </td>
                    <td class="num nowrap">{{ fmtMoney(a.target * 10000) }}</td>
                    <td class="num nowrap">{{ a.min_copper ? fmtMoney(a.min_copper) : '—' }}</td>
                    <td>
                      <span v-if="a.hit" class="gold-hit-tag">🎯 HIT</span>
                      <span v-else class="muted">{{ a.source }}</span>
                    </td>
                    <td><button class="link-btn" title="Remove" @click="goldAlertRemove(a.item_id)">✕</button></td>
                  </tr>
                </tbody>
              </table>
            </details>
          </template>

          <!-- SNIPER -->
          <template v-else-if="goldTab === 'snipe'">
            <details class="gsec" open>
              <summary class="guide-h4">Sniper — watched items under target, right now</summary>
              <p class="ah-note">
                Live prices for your watched items, polled in game every minute
                while the auction house is open (no 15-minute cooldown — this is
                the cheap browse query). <b>Advisory only:</b> nothing buys on
                its own. When a row goes green, buy it in game yourself.
              </p>
              <p class="ah-note" v-if="!goldSnipeLive">
                <span class="ah-warn">⚠️ No live feed yet.</span>
                Keep the auction house open in game with the addon loaded —
                prices appear here within a minute or two.
              </p>
              <div class="gold-add">
                <button class="chip" @click="loadGold(true)">Refresh</button>
                <span class="muted">{{ goldSnipe.length }} watched · {{ goldSnipeHits }} under target</span>
              </div>
              <p v-if="!goldSnipe.length" class="muted">
                Nothing watched yet — add a price alert or star an item first.
              </p>
              <table v-else class="guide-table">
                <thead>
                  <tr><th>Item</th><th class="num">Target</th><th class="num">Now</th>
                  <th class="num">Sold 24h</th><th>AI verdict</th><th></th></tr>
                </thead>
                <tbody>
                  <tr v-for="s in goldSnipe" :key="s.item_id" :class="{ 'gold-hit': s.hit }">
                    <td class="ah-item">
                      <img :src="s.icon" alt="" loading="lazy" @error="$event.target.style.display='none'">
                      <a :href="wowheadItem(s.item_id)" data-wowhead="" target="_blank" rel="noopener">{{ s.name }}</a>
                      <span v-if="s.live" class="gs-live-dot" title="live from in-game poll"></span>
                    </td>
                    <td class="num nowrap">{{ fmtMoney(s.target * 10000) }}</td>
                    <td class="num nowrap" :class="s.hit ? 'ah-gold' : ''">{{ s.min_copper ? fmtMoney(s.min_copper) : '—' }}
                      <span v-if="!s.live" class="muted" :title="'stale · ' + s.source">·</span>
                    </td>
                    <td class="num">{{ fmtNum(s.sold_24h) }}</td>
                    <td class="nowrap">
                      <span v-if="s.hit" class="gold-hit-tag">🎯 HIT</span>
                      <template v-if="goldAppraise[s.item_id]">
                        <span :class="goldAppraise[s.item_id].verdict === 'buy' ? 'ah-gold' : 'muted'">
                          {{ goldAppraise[s.item_id].verdict === 'buy' ? '🟢 buy' : '⚪ pass' }}
                        </span>
                        <span class="muted" v-if="goldAppraise[s.item_id].reason"> · {{ goldAppraise[s.item_id].reason }}</span>
                      </template>
                      <button v-else class="link-btn" title="Ask the AI if this is worth buying"
                              @click="goldAppraiseItem(s.item_id)">🤖</button>
                    </td>
                    <td><button class="link-btn" title="Add to buy list" @click="goldBuyAdd(s.item_id, 1)">+</button></td>
                  </tr>
                </tbody>
              </table>
            </details>
          </template>

          <!-- BUY LIST -->
          <template v-else-if="goldTab === 'buy'">
            <details class="gsec" open>
              <summary class="guide-h4">Buy list — {{ goldBuyTotal ? fmtMoney(goldBuyTotal) : 'empty' }}</summary>
              <p class="ah-note">
                Queue what to buy. Cost is live (scan first). Tick a line when
                you bought it.
              </p>
              <div class="gold-add">
                <input class="ah-search" v-model="goldBuyItem" placeholder="Item name">
                <input class="ah-search gold-num" v-model="goldBuyQty" placeholder="Qty">
                <button class="chip" @click="goldBuyAdd">Add</button>
              </div>
              <!-- guild supply: do we already have the reagents in guild bags? -->
              <p class="ah-note" v-if="goldBuy.length && guideBags">
                Guild bags hold <b>{{ fmtNum(Object.values(guideBags).reduce((n, b) => n + (b.n || 0), 0)) }}</b> tracked
                items — lines marked ✓ are already covered.
              </p>
              <p v-if="!goldBuy.length" class="muted">Nothing queued.</p>
              <table v-else class="guide-table">
                <thead>
                  <tr><th></th><th>Item</th><th class="num">Have</th><th class="num">Qty</th><th class="num">Each</th><th class="num">Cost</th><th></th></tr>
                </thead>
                <tbody>
                  <tr v-for="b in goldBuy" :key="b.id" :class="{ 'gold-done': b.done }">
                    <td><input type="checkbox" :checked="b.done" @change="goldBuyToggle(b)"></td>
                    <td class="ah-item">
                      <img :src="b.icon" alt="" loading="lazy" @error="$event.target.style.display='none'">
                      <a :href="wowheadItem(b.item_id)" data-wowhead="" target="_blank" rel="noopener">{{ b.name }}</a>
                    </td>
                    <td class="num" :class="bagHave(b.item_id) >= b.qty ? 'shop-have-cell' : 'muted'">
                      {{ bagHave(b.item_id) || '—' }}
                    </td>
                    <td class="num">{{ b.qty }}</td>
                    <td class="num nowrap muted">{{ b.min_copper ? fmtMoney(b.min_copper) : '—' }}</td>
                    <td class="num nowrap ah-gold">{{ b.cost ? fmtMoney(b.cost) : '—' }}</td>
                    <td>
                      <button class="link-btn" title="Log purchase to ledger"
                              @click="goldBuyLog(b)">💰</button>
                      <button class="link-btn" title="Remove" @click="goldBuyRemove(b.id)">✕</button>
                    </td>
                  </tr>
                </tbody>
              </table>
            </details>
          </template>

          <!-- LEDGER -->
          <template v-else-if="goldTab === 'ledger'">
            <details class="gsec" open>
              <summary class="guide-h4">Ledger — what came in and went out</summary>
              <p class="ah-note">
                Log sales, purchases and crafting. Income − expenses = net.
              </p>
              <div class="gold-add">
                <select class="ah-select" v-model="goldLedgerKind">
                  <option value="sale">Sale (income)</option>
                  <option value="buy">Buy (expense)</option>
                  <option value="craft">Craft (expense)</option>
                  <option value="other">Other</option>
                </select>
                <input class="ah-search" v-model="goldLedgerItem" placeholder="Item (optional)">
                <input class="ah-search gold-num" v-model="goldLedgerCopper" placeholder="Gold">
                <button class="chip" @click="goldLedgerAdd">Log</button>
              </div>
              <div class="gold-totals" v-if="goldLedger.length">
                <span>Income <b class="ah-gold">{{ fmtMoney(goldLedgerIncome) }}</b></span>
                <span>Expenses <b>{{ fmtMoney(goldLedgerExpense) }}</b></span>
                <span>Net <b :class="goldLedgerNet >= 0 ? 'ah-gold' : 'ah-below'">{{ fmtMoney(goldLedgerNet) }}</b></span>
              </div>
              <div class="gold-totals" v-if="goldLedgerStats && goldLedger.length">
                <span>Gold/hour <b class="ah-gold">{{ fmtMoney(goldLedgerStats.per_hour) }}</b>
                  <span class="muted">over {{ goldLedgerStats.hours.toFixed(1) }}h</span></span>
                <span>Avg sale <b>{{ fmtMoney(goldLedgerStats.avg_sale) }}</b></span>
                <span>Best day <b class="ah-gold">{{ goldLedgerStats.best_day || '—' }}</b>
                  <span v-if="goldLedgerStats.best_day">({{ fmtMoney(goldLedgerStats.best_day_net) }})</span></span>
              </div>
              <p v-if="!goldLedger.length" class="muted">No entries yet.</p>
              <table v-else class="guide-table">
                <thead>
                  <tr><th>When</th><th>Kind</th><th>Item</th><th class="num">Gold</th><th>Note</th></tr>
                </thead>
                <tbody>
                  <tr v-for="l in goldLedger" :key="l.id">
                    <td class="muted nowrap">{{ fmtAgo(l.at) }}</td>
                    <td>{{ l.kind }}</td>
                    <td>{{ l.item_name || '—' }}</td>
                    <td class="num nowrap" :class="l.kind === 'sale' || l.kind === 'income' ? 'ah-gold' : ''">{{ fmtMoney(l.copper) }}</td>
                    <td class="muted">{{ l.note }}</td>
                  </tr>
                </tbody>
              </table>
            </details>
          </template>

          <p class="ah-credit">
            Prices from your in-game scan + Blackwater Exchange ·
            <span v-if="goldScan && goldScan.items">scan {{ fmtAgo(goldScan.scanned_at) }}</span>
          </p>
        </div>
      </section>

      <!-- ================= PVP ================= -->
      <section v-show="tab === 'pvp'">
        <div class="panel">
          <h2 class="panel-title">PvP</h2>
          <p class="muted">
            Munkeklubben on the battlefield — honor, honorable kills, kill feed,
            battleground results and where we fight. Data comes from the addon
            in game (honor, HK, scoreboard) and the combat log.
          </p>

          <p v-if="pvpError" class="error">{{ pvpError }}</p>
          <p v-else-if="!pvpLoaded" class="muted">Loading PvP data…</p>

          <template v-else>
            <!-- guild totals -->
            <div class="dash" v-if="pvpTotals">
              <div class="dash-card">
                <span class="dash-num">{{ fmtNum(pvpTotals.honor) }}</span>
                <span class="dash-label">Guild honor</span>
              </div>
              <div class="dash-card">
                <span class="dash-num">{{ fmtNum(pvpTotals.hk) }}</span>
                <span class="dash-label">Honorable kills</span>
              </div>
              <div class="dash-card">
                <span class="dash-num">{{ fmtNum(pvpTotals.kills) }}</span>
                <span class="dash-label">Killing blows</span>
              </div>
              <div class="dash-card">
                <span class="dash-num">{{ fmtNum(pvpTotals.deaths) }}</span>
                <span class="dash-label">Deaths</span>
              </div>
              <div class="dash-card">
                <span class="dash-num">{{ pvpTotals.bg_wins }}/{{ pvpTotals.bg_wins + pvpTotals.bg_losses }}</span>
                <span class="dash-label">BG wins</span>
              </div>
            </div>

            <!-- my own record -->
            <div class="pvp-me" v-if="pvpMe && pvpMe.reported">
              <h3 class="guide-h4">⚔️ Your record — {{ pvpMe.stats.name }}</h3>
              <div class="pvp-me-grid">
                <span>Honor <b>{{ fmtNum(pvpMe.stats.honor) }}</b></span>
                <span>Today <b>{{ fmtNum(pvpMe.stats.honor_today) }}</b></span>
                <span>HK <b>{{ fmtNum(pvpMe.stats.hk) }}</b></span>
                <span v-if="pvpMe.stats.rank_name">Rank <b>{{ pvpMe.stats.rank_name }}</b></span>
                <span>K/D <b>{{ pvpMe.stats.kd_ratio ? pvpMe.stats.kd_ratio.toFixed(2) : '—' }}</b></span>
                <span>BGs <b>{{ pvpMe.stats.bg_wins }}W / {{ pvpMe.stats.bg_losses }}L</b></span>
              </div>
              <div class="pvp-me-cols" v-if="pvpMe.nemesis.length || pvpMe.prey.length">
                <div>
                  <span class="pvp-mini-title">😈 Your nemesis</span>
                  <span v-for="n in pvpMe.nemesis" :key="'n'+n.name" class="pvp-chip bad">
                    {{ n.name }} ×{{ n.kills }}
                  </span>
                  <span v-if="!pvpMe.nemesis.length" class="muted small">Nobody has killed you yet.</span>
                </div>
                <div>
                  <span class="pvp-mini-title">🎯 Your prey</span>
                  <span v-for="n in pvpMe.prey" :key="'p'+n.name" class="pvp-chip good">
                    {{ n.name }} ×{{ n.kills }}
                  </span>
                  <span v-if="!pvpMe.prey.length" class="muted small">No kills recorded yet.</span>
                </div>
              </div>
            </div>

            <div class="guide-chips">
              <button v-for="s in pvpSections" :key="s.id" class="chip"
                      :class="{ active: pvpTab === s.id }"
                      @click="pvpTab = s.id">{{ s.name }}</button>
            </div>

            <!-- LEADERBOARD -->
            <template v-if="pvpTab === 'board'">
              <details class="gsec" open>
                <summary class="guide-h4">Honor leaderboard</summary>
                <p class="ah-note">
                  Ranked by lifetime honor. HK = honorable kills, KB = killing
                  blows, K/D from battleground scoreboards.
                </p>
                <p v-if="!pvpLeaderboard.length" class="muted">
                  No PvP data yet — log in with the addon and the helper running.
                </p>
                <table v-else class="guide-table">
                  <thead>
                    <tr><th>#</th><th>Character</th><th class="num">Honor</th>
                    <th class="num">Today</th><th class="num">HK</th><th>Rank</th>
                    <th class="num">KB</th><th class="num">Deaths</th><th class="num">K/D</th>
                    <th class="num">BGs</th></tr>
                  </thead>
                  <tbody>
                    <tr v-for="(r, i) in pvpLeaderboard" :key="r.name + r.realm">
                      <td class="muted">{{ i + 1 }}</td>
                      <td>
                        <b :style="{ color: pvpClassColor(r.class) }">{{ r.name }}</b>
                        <span class="muted small" v-if="r.level"> · {{ r.level }}</span>
                      </td>
                      <td class="num nowrap ah-gold">{{ fmtNum(r.honor) }}</td>
                      <td class="num nowrap">{{ r.honor_today ? '+' + fmtNum(r.honor_today) : '—' }}</td>
                      <td class="num">{{ fmtNum(r.hk) }}</td>
                      <td class="nowrap">{{ r.rank_name || '—' }}</td>
                      <td class="num">{{ fmtNum(r.kb) }}</td>
                      <td class="num">{{ fmtNum(r.deaths) }}</td>
                      <td class="num nowrap">{{ r.kd_ratio ? r.kd_ratio.toFixed(2) : '—' }}</td>
                      <td class="num nowrap">{{ r.bg_wins }}W/{{ r.bg_losses }}L</td>
                    </tr>
                  </tbody>
                </table>
              </details>

              <!-- nemesis / prey boards -->
              <div class="pvp-two" v-if="pvpNemesis.length || pvpPrey.length">
                <details class="gsec" open>
                  <summary class="guide-h4">😈 Guild nemesis — who kills us most</summary>
                  <p v-if="!pvpNemesis.length" class="muted">No deaths recorded yet.</p>
                  <ul v-else class="pvp-list">
                    <li v-for="n in pvpNemesis" :key="'gn'+n.name">
                      <span>{{ n.name }}</span><b>{{ n.kills }}×</b>
                    </li>
                  </ul>
                </details>
                <details class="gsec" open>
                  <summary class="guide-h4">🎯 Guild prey — who we kill most</summary>
                  <p v-if="!pvpPrey.length" class="muted">No kills recorded yet.</p>
                  <ul v-else class="pvp-list">
                    <li v-for="n in pvpPrey" :key="'gp'+n.name">
                      <span>{{ n.name }}</span><b>{{ n.kills }}×</b>
                    </li>
                  </ul>
                </details>
              </div>
            </template>

            <!-- KILL FEED -->
            <template v-else-if="pvpTab === 'kills'">
              <details class="gsec" open>
                <summary class="guide-h4">Kill feed — witnessed in game</summary>
                <p class="ah-note">
                  Kills and deaths the addon saw in your combat log. Scope is
                  "what happened near you", not the whole server.
                </p>
                <p v-if="!pvpKills.length" class="muted">
                  No kills recorded yet — go fight someone.
                </p>
                <ul v-else class="pvp-feed">
                  <li v-for="(k, i) in pvpKills" :key="i" :class="{ death: k.death }">
                    <span class="pvp-feed-icon">{{ k.death ? '💀' : '⚔️' }}</span>
                    <span class="pvp-feed-text">
                      <template v-if="k.death">
                        <b>{{ k.killer }}</b> killed you
                      </template>
                      <template v-else>
                        <b>{{ k.killer }}</b> killed <b>{{ k.victim }}</b>
                      </template>
                    </span>
                    <span class="pvp-feed-zone muted" v-if="k.zone">{{ k.zone }}</span>
                    <span class="pvp-feed-when muted">{{ fmtAgo(k.at) }}</span>
                  </li>
                </ul>
              </details>
            </template>

            <!-- BATTLEGROUNDS -->
            <template v-else-if="pvpTab === 'bgs'">
              <details class="gsec" open>
                <summary class="guide-h4">Battlegrounds — {{ pvpBGStats.wins }}W / {{ pvpBGStats.losses }}L
                  <span v-if="pvpBGStats.total" class="muted">({{ pvpBGStats.winPct }}% win)</span></summary>
                <p class="ah-note">
                  Captured when you leave a battleground: map, win/loss, your
                  killing blows and deaths from the scoreboard.
                </p>
                <p v-if="!pvpBattlegrounds.length" class="muted">
                  No battlegrounds recorded yet.
                </p>
                <table v-else class="guide-table">
                  <thead>
                    <tr><th>When</th><th>Map</th><th>Result</th>
                    <th class="num">KB</th><th class="num">Deaths</th><th>Player</th></tr>
                  </thead>
                  <tbody>
                    <tr v-for="(b, i) in pvpBattlegrounds" :key="i">
                      <td class="muted nowrap">{{ fmtAgo(b.at) }}</td>
                      <td>{{ b.map }}</td>
                      <td>
                        <span :class="b.result === 'win' ? 'pvp-win' : 'pvp-loss'">
                          {{ b.result === 'win' ? 'WIN' : 'LOSS' }}
                        </span>
                      </td>
                      <td class="num">{{ b.kb }}</td>
                      <td class="num">{{ b.deaths }}</td>
                      <td class="muted">{{ b.name }}</td>
                    </tr>
                  </tbody>
                </table>
              </details>
            </template>

            <!-- ZONES -->
            <template v-else-if="pvpTab === 'zones'">
              <details class="gsec" open>
                <summary class="guide-h4">Where the guild fights</summary>
                <p class="ah-note">
                  Zones ranked by kills + deaths the addon witnessed. Green =
                  kills we made, red = deaths we suffered.
                </p>
                <p v-if="!pvpZones.length" class="muted">
                  No zone data yet — kills and deaths fill this in.
                </p>
                <div v-else class="pvp-zones">
                  <div v-for="z in pvpZones" :key="z.zone" class="pvp-zone">
                    <span class="pvp-zone-name">{{ z.zone }}</span>
                    <div class="pvp-zone-bars">
                      <div class="pvp-zone-bar good"
                           :style="{ width: ((z.kills / pvpZoneMax) * 100) + '%' }"
                           :title="z.kills + ' kills'"></div>
                      <div class="pvp-zone-bar bad"
                           :style="{ width: ((z.deaths / pvpZoneMax) * 100) + '%' }"
                           :title="z.deaths + ' deaths'"></div>
                    </div>
                    <span class="pvp-zone-nums">
                      <b class="pvp-win">{{ z.kills }}</b> / <b class="pvp-loss">{{ z.deaths }}</b>
                    </span>
                  </div>
                </div>
              </details>
            </template>

            <!-- READINESS -->
            <template v-else-if="pvpTab === 'ready'">
              <details class="gsec" open>
                <summary class="guide-h4">PvP readiness — gear gaps</summary>
                <p class="ah-note">
                  Flags empty gear slots and slots far below a character's own
                  average item level. Honest limit: the addon sends slot + ilvl
                  only — no enchant or gem data — so this is a gear check, not a
                  full audit.
                </p>
                <p v-if="!pvpReadiness.length" class="muted">
                  Every synced character has all slots filled. 🎉
                </p>
                <div v-else class="pvp-ready">
                  <div v-for="r in pvpReadiness" :key="r.name" class="pvp-ready-row">
                    <span class="pvp-ready-name" :style="{ color: pvpClassColor(r.class) }">
                      {{ r.name }} <span class="muted small">· {{ r.level }} · avg {{ r.avg_ilvl }}</span>
                    </span>
                    <span class="pvp-ready-issues">
                      <span v-for="(iss, i) in r.issues" :key="i" class="pvp-chip bad">{{ iss }}</span>
                    </span>
                  </div>
                </div>
              </details>
            </template>
          </template>
        </div>
      </section>

      <!-- ================= ANNOUNCEMENTS ================= -->
      <section v-show="tab === 'news'">
        <div class="panel">
          <h2 class="panel-title">Guild News</h2>
          <p v-if="annError" class="error">Could not load announcements.</p>
          <p v-else-if="!announcements" class="muted">Loading…</p>
          <p v-else-if="announcements.length === 0" class="muted">
            The notice board is empty.
          </p>
          <article v-for="a in announcements" :key="a.id" class="notice" :data-pulse-ref="'announcement:' + a.id">
            <div class="notice-head">
              <h3>{{ a.title }}</h3>
              <time>{{ formatDate(a.created_at) }}</time>
            </div>
            <p>{{ a.body }}</p>
          </article>

          <details class="post-box">
            <summary>Post an announcement (guild members)</summary>
            <form @submit.prevent="postAnnouncement">
              <input
                v-model="newTitle"
                type="text"
                placeholder="Title"
                required
                maxlength="120"
              />
              <textarea
                v-model="newBody"
                placeholder="Message for Munkeklubben…"
                rows="3"
              ></textarea>
              <div class="post-row">
                <input
                  v-model="postToken"
                  type="password"
                  placeholder="Your member token"
                  required
                />
                <button type="submit" :disabled="posting">
                  {{ posting ? "Posting…" : "Post" }}
                </button>
              </div>
              <p v-if="postError" class="error">{{ postError }}</p>
              <p v-if="postOk" class="ok">Posted ✓</p>
            </form>
          </details>
        </div>
      </section>

      <!-- ================= GUILD BOARD ================= -->
      <section v-show="tab === 'board'">
        <div class="panel">
          <h2 class="panel-title">Guild Board <span class="hint">— orders & events</span></h2>

          <div class="board-top">
            <div class="guide-chips">
              <button class="chip" :class="{ active: boardTab === 'orders' }" @click="boardTab = 'orders'">
                Crafting Orders<span v-if="board && board.orders.filter(o => o.status !== 'done').length">
                  ({{ board.orders.filter(o => o.status !== 'done').length }})</span>
              </button>
              <button class="chip" :class="{ active: boardTab === 'lfm' }" @click="boardTab = 'lfm'">
                Looking for group<span v-if="board && board.lfm && board.lfm.filter(o => o.status !== 'done').length">
                  ({{ board.lfm.filter(o => o.status !== 'done').length }})</span>
              </button>
              <button class="chip" :class="{ active: boardTab === 'events' }" @click="boardTab = 'events'">
                Events<span v-if="board && board.events.length"> ({{ board.events.length }})</span>
              </button>
            </div>
            <select v-model="rsvpName" class="ah-select" title="Your name (for RSVPs and claims)">
              <option value="">Your name…</option>
              <option v-for="c in characters" :key="c.id" :value="c.name">{{ fullName(c) }}</option>
            </select>
          </div>

          <p v-if="boardError" class="error">{{ boardError }}</p>
          <p v-else-if="!board" class="muted">Loading the board…</p>

          <!-- crafting orders -->
          <template v-else-if="boardTab === 'orders'">
            <details class="post-box">
              <summary>Post a crafting order</summary>
              <form @submit.prevent="addOrder" class="board-form">
                <input v-model="newOrder.item_name" type="text" placeholder="What do you need? (e.g. Thorium Bar)" required maxlength="80" />
                <input v-model="newOrder.qty" type="number" min="1" max="10000" class="qty-input" title="Quantity" />
                <input v-model="newOrder.wanted_by" type="text" placeholder="Needed by (optional, e.g. Sunday raid)" maxlength="60" />
                <input v-model="newOrder.note" type="text" placeholder="Note (optional)" maxlength="120" />
                <button type="submit">Post order</button>
              </form>
            </details>

            <p v-if="!board.orders.length" class="muted">No orders yet — be the first to ask.</p>
            <div v-for="o in board.orders" :key="o.id" class="board-card" :class="{ done: o.status === 'done' }" :data-pulse-ref="'order:' + o.id">
              <div class="bc-main">
                <b>{{ o.qty }}× {{ o.item_name }}</b>
                <span v-if="o.wanted_by" class="bc-when">needed by {{ o.wanted_by }}</span>
                <span v-if="o.note" class="bc-note">{{ o.note }}</span>
              </div>
              <div class="bc-side">
                <span v-if="o.status === 'claimed'" class="bc-claim">🔨 {{ o.claimed_by }} is on it</span>
                <span v-else-if="o.status === 'done'" class="bc-done">✓ done</span>
                <button v-if="o.status === 'open'" class="chip" @click="setOrderStatus(o, 'claimed')">I'll craft it</button>
                <button v-if="o.status === 'claimed'" class="chip" @click="setOrderStatus(o, 'done')">Done</button>
                <button v-if="o.status !== 'done'" class="chip" @click="setOrderStatus(o, 'open')">Unclaim</button>
                <button class="star" title="Remove order" @click="removeOrder(o)">✕</button>
              </div>
            </div>
          </template>

          <!-- looking for group: dungeon/quest groups (posted from Quests tab) -->
          <template v-else-if="boardTab === 'lfm'">
            <p v-if="!board.lfm || !board.lfm.length" class="muted">
              No groups forming right now — post one from a dungeon quest in the Quests tab.
            </p>
            <div v-for="o in (board.lfm || [])" :key="o.id" class="board-card" :class="{ done: o.status === 'done' }" :data-pulse-ref="'lfm:' + o.id">
              <div class="bc-main">
                <b>🏰 {{ o.item_name }}</b>
                <span v-if="o.note" class="bc-note">{{ o.note }}</span>
              </div>
              <div class="bc-side">
                <span v-if="o.claimed_by" class="bc-claim">👥 {{ o.claimed_by }}</span>
                <span v-else-if="o.status === 'done'" class="bc-done">✓ done</span>
                <button v-if="o.status !== 'done'" class="chip"
                        :disabled="!rsvpName || (o.claimed_by || '').split(',').map(s => s.trim()).includes(rsvpName)"
                        @click="setOrderStatus(o, 'claimed')">I'm in</button>
                <button v-if="o.status !== 'done' && rsvpName && (o.claimed_by || '').split(',').map(s => s.trim()).includes(rsvpName)"
                        class="chip" @click="setOrderStatus(o, 'open')">I'm out</button>
                <button v-if="o.status !== 'done'" class="chip" @click="setOrderStatus(o, 'done')">Done</button>
                <button class="star" title="Remove" @click="removeOrder(o)">✕</button>
              </div>
            </div>
          </template>

          <!-- events -->
          <template v-else>
            <details class="post-box">
              <summary>Create an event</summary>
              <form @submit.prevent="addEvent" class="board-form">
                <input v-model="newEvent.title" type="text" placeholder="Title (e.g. Zul'Gurub raid)" required maxlength="80" />
                <input v-model="newEvent.when_text" type="text" placeholder="When (e.g. Saturday 20:00 server)" maxlength="80" />
                <input v-model="newEvent.note" type="text" placeholder="Note (optional)" maxlength="160" />
                <button type="submit">Create event</button>
              </form>
            </details>

            <p v-if="!board.events.length" class="muted">No events yet — plan the first one.</p>
            <div v-for="e in board.events" :key="e.id" class="board-card" :data-pulse-ref="'event:' + e.id">
              <div class="bc-main">
                <b>{{ e.title }}</b>
                <span v-if="e.when_text" class="bc-when">🗓 {{ e.when_text }}</span>
                <span v-if="e.note" class="bc-note">{{ e.note }}</span>
              </div>
              <div class="bc-rsvp">
                <button class="rsvp-btn" :class="{ on: myRsvp(e) === 'yes' }" @click="rsvp(e, 'yes')">
                  ✓ Going {{ rsvpCount(e, 'yes') || '' }}
                </button>
                <button class="rsvp-btn maybe" :class="{ on: myRsvp(e) === 'maybe' }" @click="rsvp(e, 'maybe')">
                  ? Maybe {{ rsvpCount(e, 'maybe') || '' }}
                </button>
                <button class="rsvp-btn no" :class="{ on: myRsvp(e) === 'no' }" @click="rsvp(e, 'no')">
                  ✕ Can't {{ rsvpCount(e, 'no') || '' }}
                </button>
                <button class="star" title="Remove event" @click="removeEvent(e)">✕</button>
              </div>
              <!-- raid roles: sign up as tank / heal / dps -->
              <div class="role-row">
                <span class="role-label">Role:</span>
                <button v-for="r in raidRoles" :key="r.key" class="role-chip"
                        :class="{ on: myRole(e) === r.key }"
                        :title="'Sign up as ' + r.name"
                        @click="setRole(e, r.key)">
                  {{ r.icon }} {{ r.name }}<i v-if="roleCount(e, r.key)">{{ roleCount(e, r.key) }}</i>
                </button>
              </div>
              <p v-if="roleBreak(e)" class="role-break">{{ roleBreak(e) }}</p>
            </div>
          </template>
        </div>
      </section>

      <!-- ================= ROLEPLAY ================= -->
      <section v-show="tab === 'roleplay'">
        <div class="panel">
          <h2 class="panel-title">Roleplay <span class="hint">— Munkeklubben in character · RPPVP</span></h2>

          <div class="board-top">
            <div class="guide-chips">
              <button class="chip" :class="{ active: rpTab === 'profiles' }" @click="rpTab = 'profiles'">
                Characters<span v-if="rp && rp.profiles.length"> ({{ rp.profiles.length }})</span>
              </button>
              <button class="chip" :class="{ active: rpTab === 'journals' }" @click="rpTab = 'journals'">
                Journals<span v-if="rp && rp.journals.length"> ({{ rp.journals.length }})</span>
              </button>
              <button class="chip" :class="{ active: rpTab === 'scenes' }" @click="rpTab = 'scenes'">
                Scenes<span v-if="rp && rp.scenes.length"> ({{ rp.scenes.length }})</span>
              </button>
              <button class="chip" :class="{ active: rpTab === 'lore' }" @click="rpTab = 'lore'">
                Lore<span v-if="rp && rp.lore.length"> ({{ rp.lore.length }})</span>
              </button>
              <button class="chip" :class="{ active: rpTab === 'coach' }" @click="rpTab = 'coach'; loadChatlog()">
                🤖 AI Coach
              </button>
            </div>
            <select v-model="rsvpName" class="ah-select" title="Your name — posts are attributed to this player">
              <option value="">Your name…</option>
              <option v-for="c in characters" :key="c.id" :value="c.name">{{ fullName(c) }}</option>
            </select>
          </div>

          <p v-if="!postToken" class="muted small">
            ✎ Posting needs your member token — set it once on the Announcements tab.
            (Running the MunkeHub helper? It fills this in automatically.)
          </p>
          <p v-else-if="tokenSource === 'helper'" class="muted small">
            🔑 Token loaded automatically from your MunkeHub helper.
          </p>
          <p v-if="rpSuggestErr" class="error">{{ rpSuggestErr }}</p>
          <p v-if="rpError" class="error">{{ rpError }}</p>
          <p v-else-if="!rp" class="muted">Loading the chronicle…</p>

          <!-- character profiles -->
          <template v-else-if="rpTab === 'profiles'">
            <details class="post-box">
              <summary>{{ profileExists ? 'Edit character profile' : 'Write a character profile' }}</summary>
              <form @submit.prevent="saveProfile" class="board-form rp-form">
                <select v-model="rpProfile.character" required>
                  <option value="" disabled>Character…</option>
                  <option v-for="c in profileChars" :key="c.name + c.realm" :value="c.name">{{ fullName(c) }}</option>
                </select>
                <p v-if="rpMe && rpMe.characters && rpMe.characters.length" class="muted small">
                  Profiles are limited to your own characters — you own what you write.
                </p>

                <!-- AI full-profile draft: game data -> ready-made profile preview -->
                <div class="rp-draft-row">
                  <button type="button" class="ai-btn big" :disabled="rpDrafting || !rpProfile.character"
                          :title="rpProfile.character ? 'Let the AI write a full profile from this character\u2019s game data' : 'Pick your character first'"
                          @click="draftProfile">
                    {{ rpDrafting ? '✍ Writing your profile…' : '✨ Write my profile with AI' }}
                  </button>
                  <span v-if="!rpProfile.character" class="muted small">pick your character first</span>
                </div>

                <!-- draft preview: read it, then use or discard -->
                <div v-if="rpDraft" class="rp-preview">
                  <div class="rp-preview-head">
                    <b>AI draft for {{ rpDraft.character || rpProfile.character }}</b>
                    <span class="muted small">read it, tweak anything, then use or discard</span>
                  </div>
                  <div class="rp-preview-field"><label>Summary</label><p>{{ rpDraft.summary }}</p></div>
                  <div class="rp-preview-field"><label>Backstory</label><p class="rp-text">{{ rpDraft.backstory }}</p></div>
                  <div class="rp-preview-field"><label>Appearance</label><p class="rp-text">{{ rpDraft.appearance }}</p></div>
                  <div class="rp-preview-field"><label>Personality</label><p class="rp-text">{{ rpDraft.personality }}</p></div>
                  <div class="rp-preview-field"><label>RP rules</label><p class="rp-text">{{ rpDraft.rp_rules }}</p></div>
                  <div class="rp-preview-actions">
                    <button type="button" @click="useDraft">✓ Use this draft</button>
                    <button type="button" class="rp-cancel" @click="rpDraft = null">Discard</button>
                  </div>
                </div>
                <div class="rp-field">
                  <input v-model="rpProfile.summary" type="text" placeholder="One-line summary (e.g. Exiled priestess of the Light, now sells herbs in Orgrimmar)" maxlength="160" />
                  <button type="button" class="ai-btn" :disabled="rpSuggesting.summary"
                          title="Ask the AI for a suggestion (DeepSeek)"
                          @click="suggestRP('summary', 'rpProfile', 'summary')">{{ rpSuggesting.summary ? '…' : '✨ AI' }}</button>
                </div>
                <div class="rp-field">
                  <textarea v-model="rpProfile.backstory" placeholder="Backstory — where they come from, what brought them to Azeroth's war…" rows="5"></textarea>
                  <button type="button" class="ai-btn" :disabled="rpSuggesting.backstory"
                          title="Ask the AI for a suggestion (DeepSeek)"
                          @click="suggestRP('backstory', 'rpProfile', 'backstory')">{{ rpSuggesting.backstory ? '…' : '✨ AI' }}</button>
                </div>
                <div class="rp-field">
                  <textarea v-model="rpProfile.appearance" placeholder="Appearance — how they look, scars, gear style, tells…" rows="3"></textarea>
                  <button type="button" class="ai-btn" :disabled="rpSuggesting.appearance"
                          title="Ask the AI for a suggestion (DeepSeek)"
                          @click="suggestRP('appearance', 'rpProfile', 'appearance')">{{ rpSuggesting.appearance ? '…' : '✨ AI' }}</button>
                </div>
                <div class="rp-field">
                  <textarea v-model="rpProfile.personality" placeholder="Personality — temper, habits, how they treat strangers…" rows="3"></textarea>
                  <button type="button" class="ai-btn" :disabled="rpSuggesting.personality"
                          title="Ask the AI for a suggestion (DeepSeek)"
                          @click="suggestRP('personality', 'rpProfile', 'personality')">{{ rpSuggesting.personality ? '…' : '✨ AI' }}</button>
                </div>
                <div class="rp-field">
                  <textarea v-model="rpProfile.rp_rules" placeholder="RP rules — tone, limits, how others should approach this character (OOC notes welcome here)" rows="3"></textarea>
                  <button type="button" class="ai-btn" :disabled="rpSuggesting.rp_rules"
                          title="Ask the AI for a suggestion (DeepSeek)"
                          @click="suggestRP('rp_rules', 'rpProfile', 'rp_rules')">{{ rpSuggesting.rp_rules ? '…' : '✨ AI' }}</button>
                </div>
                <button type="submit">Save profile</button>
                <button type="button" class="rp-cancel" @click="resetProfile">Clear</button>
              </form>
            </details>

            <p v-if="!rp.profiles.length" class="muted">No profiles yet — write the first one.</p>
            <div v-for="p in rp.profiles" :key="p.character" class="rp-card" :data-pulse-ref="'profile:' + p.character">
              <div class="rp-head">
                <b>{{ p.character }}</b>
                <span v-if="p.author && p.author !== p.character" class="bc-note">played by {{ p.author }}</span>
                <span class="bc-when">updated {{ fmtAgo(p.updated_at) }}</span>
                <span class="rp-tools" v-if="canEditProfile(p)">
                  <button class="star" title="Edit profile" @click="editProfile(p)">✎</button>
                  <button class="star" title="Remove profile" @click="removeRP('profiles', p.character)">✕</button>
                </span>
              </div>
              <p v-if="p.summary" class="rp-summary">{{ p.summary }}</p>
              <details v-if="p.backstory" class="rp-fields">
                <summary>Backstory</summary>
                <p class="rp-text">{{ p.backstory }}</p>
              </details>
              <details v-if="p.appearance" class="rp-fields">
                <summary>Appearance</summary>
                <p class="rp-text">{{ p.appearance }}</p>
              </details>
              <details v-if="p.personality" class="rp-fields">
                <summary>Personality</summary>
                <p class="rp-text">{{ p.personality }}</p>
              </details>
              <details v-if="p.rp_rules" class="rp-fields">
                <summary>RP rules / how to play with them</summary>
                <p class="rp-text">{{ p.rp_rules }}</p>
              </details>
            </div>
          </template>

          <!-- journals -->
          <template v-else-if="rpTab === 'journals'">
            <details class="post-box">
              <summary>Write a journal entry</summary>
              <form @submit.prevent="addJournal" class="board-form rp-form">
                <select v-model="rpJournal.character" required>
                  <option value="" disabled>Writing as…</option>
                  <option v-for="c in profileChars" :key="c.name + c.realm" :value="c.name">{{ fullName(c) }}</option>
                </select>
                <div class="rp-field">
                  <input v-model="rpJournal.title" type="text" placeholder="Title (e.g. Nightfall on the Zeppelin)" required maxlength="120" />
                  <button type="button" class="ai-btn" :disabled="rpSuggesting.journal_title"
                          title="Ask the AI for a suggestion (DeepSeek)"
                          @click="suggestRP('journal_title', 'rpJournal', 'title')">{{ rpSuggesting.journal_title ? '…' : '✨ AI' }}</button>
                </div>
                <div class="rp-field">
                  <textarea v-model="rpJournal.body" placeholder="In character…" rows="7" required></textarea>
                  <button type="button" class="ai-btn" :disabled="rpSuggesting.journal_body"
                          title="Ask the AI for a suggestion (DeepSeek)"
                          @click="suggestRP('journal_body', 'rpJournal', 'body')">{{ rpSuggesting.journal_body ? '…' : '✨ AI' }}</button>
                </div>
                <button type="submit">Post entry</button>
              </form>
            </details>

            <p v-if="!rp.journals.length" class="muted">The journals are blank — first entry wins.</p>
            <div v-for="j in rp.journals" :key="j.id" class="rp-card" :data-pulse-ref="'journal:' + j.id">
              <div class="rp-head">
                <b>{{ j.title }}</b>
                <span class="bc-when">{{ j.character }}<template v-if="j.author && j.author !== j.character"> · {{ j.author }}</template> · {{ fmtAgo(j.created_at) }}</span>
                <span class="rp-tools" v-if="canEditEntry(j)">
                  <button class="star" title="Remove entry" @click="removeRP('journals', j.id)">✕</button>
                </span>
              </div>
              <p class="rp-text">{{ j.body }}</p>
            </div>
          </template>

          <!-- scenes -->
          <template v-else-if="rpTab === 'scenes'">
            <details class="post-box">
              <summary>Log a scene (a played-out encounter)</summary>
              <form @submit.prevent="addScene" class="board-form rp-form">
                <div class="rp-field">
                  <input v-model="rpScene.title" type="text" placeholder="Scene title (e.g. The bargain at the Broken Keel)" required maxlength="120" />
                  <button type="button" class="ai-btn" :disabled="rpSuggesting.scene_title"
                          title="Ask the AI for a suggestion (DeepSeek)"
                          @click="suggestRP('scene_title', 'rpScene', 'title')">{{ rpSuggesting.scene_title ? '…' : '✨ AI' }}</button>
                </div>
                <input v-model="rpScene.participants" type="text" placeholder="Participants (names, comma-separated)" maxlength="200" />
                <input v-model="rpScene.when_text" type="text" placeholder="When (e.g. Friday night, before the siege)" maxlength="80" />
                <input v-model="rpScene.location" type="text" placeholder="Where (e.g. Orgrimmar, the Valley of Spirits)" maxlength="120" />
                <div class="rp-field">
                  <textarea v-model="rpScene.body" placeholder="The scene itself — dialogue, action, how it ended…" rows="8" required></textarea>
                  <button type="button" class="ai-btn" :disabled="rpSuggesting.scene_body"
                          title="Ask the AI for a suggestion (DeepSeek)"
                          @click="suggestRP('scene_body', 'rpScene', 'body')">{{ rpSuggesting.scene_body ? '…' : '✨ AI' }}</button>
                </div>
                <button type="submit">Log scene</button>
              </form>
            </details>

            <p v-if="!rp.scenes.length" class="muted">No scenes logged yet — transcribe the first one.</p>
            <div v-for="s in rp.scenes" :key="s.id" class="rp-card" :data-pulse-ref="'scene:' + s.id">
              <div class="rp-head">
                <b>{{ s.title }}</b>
                <span class="bc-when">{{ fmtAgo(s.created_at) }}</span>
                <span class="rp-tools" v-if="canEditEntry(s)">
                  <button class="star" title="Remove scene" @click="removeRP('scenes', s.id)">✕</button>
                </span>
              </div>
              <p class="bc-note">
                <template v-if="s.participants">👥 {{ s.participants }}</template>
                <template v-if="s.when_text"> · 🗓 {{ s.when_text }}</template>
                <template v-if="s.location"> · 📍 {{ s.location }}</template>
                <template v-if="s.author"> · ✎ {{ s.author }}</template>
              </p>
              <p class="rp-text">{{ s.body }}</p>
            </div>
          </template>

          <!-- lore wiki -->
          <template v-else-if="rpTab === 'lore'">
            <details class="post-box">
              <summary>{{ rpLoreEditing ? 'Edit lore entry' : 'Add a lore entry' }}</summary>
              <form @submit.prevent="saveLore" class="board-form rp-form">
                <div class="rp-field">
                  <input v-model="rpLore.title" type="text" placeholder="Title (same title = edit existing entry)" required maxlength="120" />
                  <button type="button" class="ai-btn" :disabled="rpSuggesting.lore_title"
                          title="Ask the AI for a suggestion (DeepSeek)"
                          @click="suggestRP('lore_title', 'rpLore', 'title')">{{ rpSuggesting.lore_title ? '…' : '✨ AI' }}</button>
                </div>
                <select v-model="rpLore.category">
                  <option v-for="cat in rpLoreCats" :key="cat" :value="cat">{{ cat }}</option>
                </select>
                <div class="rp-field">
                  <textarea v-model="rpLore.body" placeholder="The lore — place, faction, person, event…" rows="7" required></textarea>
                  <button type="button" class="ai-btn" :disabled="rpSuggesting.lore_body"
                          title="Ask the AI for a suggestion (DeepSeek)"
                          @click="suggestRP('lore_body', 'rpLore', 'body')">{{ rpSuggesting.lore_body ? '…' : '✨ AI' }}</button>
                </div>
                <button type="submit">Save entry</button>
                <button v-if="rpLoreEditing" type="button" class="rp-cancel" @click="resetLore">Cancel edit</button>
              </form>
            </details>

            <p v-if="!rp.lore.length" class="muted">The chronicles are empty — write our first lore entry.</p>
            <div v-for="l in rp.lore" :key="l.id" class="rp-card" :data-pulse-ref="'lore:' + l.id">
              <div class="rp-head">
                <span class="rp-cat">{{ l.category }}</span>
                <b>{{ l.title }}</b>
                <span class="bc-when">{{ l.author }} · {{ fmtAgo(l.updated_at) }}</span>
                <span class="rp-tools">
                  <button class="star" title="Edit entry" @click="editLore(l)">✎</button>
                  <button v-if="canEditEntry(l)" class="star" title="Remove entry" @click="removeRP('lore', l.id)">✕</button>
                </span>
              </div>
              <p class="rp-text">{{ l.body }}</p>
            </div>
          </template>

          <!-- AI RP coach -->
          <template v-else>
            <div class="coach-wrap">
              <div class="coach-head">
                <div>
                  <b>🤖 AI Roleplay Coach</b>
                  <p class="muted small">
                    Stuck on what to say? Ask the coach. It reads your character profile
                    and your recent in-game chat (say, yell, emote, party, raid, guild, whisper)
                    and suggests lines you can paste into the game.
                  </p>
                </div>
                <select v-model="coachCharacter" class="ah-select" @change="loadChatlog()">
                  <option value="">Character…</option>
                  <option v-for="c in profileChars" :key="c.name + c.realm" :value="c.name">{{ fullName(c) }}</option>
                </select>
              </div>

              <p v-if="!postToken" class="muted small">
                ✎ The coach needs your member token — set it once on the Announcements tab.
              </p>

              <details class="coach-log" v-if="chatlogLines.length">
                <summary>👁 What the coach can see ({{ chatlogLines.length }} recent lines)</summary>
                <div class="coach-lines">
                  <div v-for="(l, i) in chatlogLines" :key="i" class="coach-line">
                    <span class="coach-ch">{{ l.channel }}</span>
                    <b>{{ l.speaker }}</b>
                    <span>{{ l.body }}</span>
                  </div>
                </div>
              </details>
              <p v-else-if="coachCharacter" class="muted small">
                No recent chat yet — the helper uploads it while you play (needs chat logging on: <code>/mh chatlog</code>).
              </p>

              <form class="coach-form" @submit.prevent="askCoach">
                <textarea v-model="coachQuestion" rows="3"
                          placeholder="e.g. A stranger just insulted my honour in the tavern — what do I say?"
                          :disabled="coachLoading"></textarea>
                <button type="submit" :disabled="coachLoading || !coachQuestion.trim()">
                  {{ coachLoading ? 'Thinking…' : 'Ask the coach' }}
                </button>
              </form>

              <p v-if="coachError" class="error">{{ coachError }}</p>

              <div v-if="coachResult" class="coach-result">
                <p v-if="coachResult.reply" class="coach-reply">{{ coachResult.reply }}</p>
                <div v-if="coachResult.suggestions && coachResult.suggestions.length" class="coach-sugg">
                  <p class="muted small">Lines you could say:</p>
                  <div v-for="(s, i) in coachResult.suggestions" :key="i" class="coach-sugg-line">
                    <span>{{ s }}</span>
                    <button type="button" class="star" title="Copy" @click="copyText(s)">⧉</button>
                  </div>
                </div>
                <p v-if="coachResult.tip" class="coach-tip">💡 {{ coachResult.tip }}</p>
              </div>
            </div>
          </template>
        </div>
      </section>

      <!-- ================= SETUP GUIDE ================= -->
      <section v-show="tab === 'guide'">
        <div class="panel">
          <h2 class="panel-title">Setup Guide</h2>

          <div class="guide-intro">
            <p>
              <strong>MunkeHub</strong> shows our guild on this website — every
              character and all guild news in one place. Getting your character
              on here takes about 2 minutes and you only do it once.
            </p>
          </div>

          <div class="explain-card">
            <h3>🧩 What is the Add-on?</h3>
            <p>
              A small file for World of Warcraft that reads your character
              (name, level, class, gear) and shares it with the guild.
              <strong>It does not change the game</strong> — no cheats, no
              gameplay changes. It just reads your character sheet.
            </p>
          </div>

          <div class="explain-card">
            <h3>🤖 What is the Helper?</h3>
            <p>
              A tiny program that uploads your stats to the website
              automatically. <strong>You do NOT need it</strong> — without it,
              your stats sync whenever Emil is online in-game. Run it only if
              you want your stats to update instantly.
            </p>
          </div>

          <h3 class="steps-title">Step by step</h3>
          <ol class="steps">
            <li>
              <strong>Download</strong> the package with the button below.
            </li>
            <li>
              <strong>Open the zip file</strong> → right-click it →
              <em>Extract All</em> → Extract.
            </li>
            <li>
              <strong>Copy the <code>MunkeHub</code> folder</strong> into your
              WoW AddOns folder:
              <code class="path">World of Warcraft\_forever_\Interface\AddOns</code>
            </li>
            <li>
              <strong>Start World of Warcraft.</strong> At the character select
              screen, click <em>AddOns</em> (bottom left) and make sure
              <strong>MunkeHub</strong> is ticked.
            </li>
            <li>
              <strong>Log in</strong> and type: <code>/reload</code>.
            </li>
            <li>
              <strong>Done!</strong> Your character appears on the
              <a href="#" @click.prevent="tab = 'roster'">Guild Roster</a>
              within a few minutes.
            </li>
          </ol>

          <div class="guide-download">
            <a class="download-btn big" href="/api/v1/download" download>
              ⬇ Download MunkeHub Setup
            </a>
            <p class="muted small">
              Contains: the add-on, the helper, and a README with these steps.
            </p>
          </div>

          <details class="post-box">
            <summary>Optional: instant sync with the Helper (for the impatient)</summary>
            <div class="helper-steps">
              <ol>
                <li>Ask Emil for your personal token.</li>
                <li>Double-click <code>munkehub-helper.exe</code> from the zip.
                  Server address: just press Enter (it defaults to
                  <code>http://87.62.99.97:4712</code>).</li>
                <li>Paste your token when asked — it's remembered from then on.</li>
                <li>Type <code>munkehub-helper.exe -install</code> once — it then
                  starts with Windows, silently in the background.</li>
              </ol>
              <p class="muted small">
                Your stats then appear on the website within ~10 seconds of
                logging in or typing <code>/reload</code> in game.
              </p>
              <p class="muted small">
                Bonus: while the helper runs, this website logs you in
                automatically — no more pasting tokens in the browser.
              </p>
              <p class="muted small">
                The helper updates itself automatically — you never need to
                download a new version.
              </p>
            </div>
          </details>
        </div>
      </section>

      <!-- ================= CHANGELOG ================= -->
      <section v-show="tab === 'changelog'">
        <div class="panel">
          <h2 class="panel-title">
            Changelog
            <span class="cl-current">v{{ webVersion }}</span>
          </h2>
          <p class="cl-intro muted">
            What changed in MunkeHub — newest first.
          </p>
          <div v-for="rel in changelog" :key="rel.version" class="cl-release">
            <div class="cl-head">
              <span class="cl-ver">v{{ rel.version }}</span>
              <span class="cl-date">{{ rel.date }}</span>
            </div>
            <ul class="cl-list">
              <li v-for="(e, i) in rel.entries" :key="i">{{ e }}</li>
            </ul>
          </div>
        </div>
      </section>

      <!-- item detail popup: 7-day chart + price facts -->
      <div v-if="itemPopup" class="popup-backdrop" @click.self="closeItem">
        <div class="item-popup">
          <div class="popup-head">
            <h3>{{ itemPopup.name }}</h3>
            <button class="star" title="Close" @click="closeItem">✕</button>
          </div>
          <p v-if="!itemPopup.price" class="muted">No price data for this item.</p>
          <template v-else>
            <div class="popup-stats">
              <div class="popup-stat">
                <span class="dash-num">{{ fmtMoney(itemPopup.price.min) }}</span>
                <span class="dash-label">Cheapest now</span>
              </div>
              <div class="popup-stat">
                <span class="dash-num">{{ fmtMoney(itemPopup.price.avg7 || 0) }}</span>
                <span class="dash-label">7-day average</span>
              </div>
              <div class="popup-stat">
                <span class="dash-num">{{ fmtNum(itemPopup.price.units) }}</span>
                <span class="dash-label">Units for sale</span>
              </div>
              <div class="popup-stat">
                <span class="dash-num">{{ fmtNum(itemPopup.price.sold24h) }}</span>
                <span class="dash-label">Sold, 24 h</span>
              </div>
            </div>
            <svg v-if="itemPopup.points.length > 1" class="popup-spark" viewBox="0 0 300 60" preserveAspectRatio="none">
              <polyline :points="popupSpark(itemPopup.points)" />
            </svg>
            <p v-else class="muted small">Not enough history yet — the chart fills in as hourly snapshots accumulate.</p>
            <p class="muted small">
              <a :href="wowheadItem(itemPopup.id)" data-wowhead="" target="_blank" rel="noopener">View on Wowhead ↗</a>
            </p>
          </template>
        </div>
      </div>

      </main>

    <!-- ================= MUNKEAI (floating chat) ================= -->
    <!-- The button hides while the window is open — the window's own —
         button closes it, so the two never overlap. -->
    <button v-if="!aiOpen" class="ai-fab" @click="toggleAI" title="Ask MunkeAI">
      <span class="ai-fab-ico">🤖</span>
      <span v-if="aiUnread" class="ai-fab-badge">{{ aiUnread }}</span>
    </button>

    <div v-if="aiOpen" class="ai-window" role="dialog" aria-label="MunkeAI chat">
      <div class="ai-win-head">
        <span class="ai-win-title">🤖 MunkeAI</span>
        <span class="ai-win-sub">ask about the game or the guild</span>
        <span class="ai-win-tools">
          <button type="button" class="ai-win-btn" v-if="aiMessages.length"
                  title="Start a new chat" @click="resetAI">⟲</button>
          <button type="button" class="ai-win-btn ai-win-close" title="Close MunkeAI"
                  @click="aiOpen = false">✕</button>
        </span>
      </div>

      <p v-if="aiStatus && aiStatus.configured === false" class="error ai-win-err">
        MunkeAI is not configured on the server (OPENROUTER_API_KEY missing).
      </p>

      <div class="ai-thread" ref="aiThread">
        <div v-if="!aiMessages.length" class="ai-empty">
          <p class="muted small">Try one of these:</p>
          <div class="ai-suggest">
            <button v-for="(s, i) in aiStarters" :key="i" class="chip sm"
                    @click="askAI(s)">{{ s }}</button>
          </div>
        </div>
        <div v-for="(m, i) in aiMessages" :key="i" class="ai-msg" :class="'ai-' + m.role">
          <span class="ai-who">{{ m.role === 'user' ? 'You' : 'MunkeAI' }}</span>
          <div class="ai-bubble" v-html="aiHtml(m.content)"></div>
        </div>
        <div v-if="aiLoading" class="ai-msg ai-assistant">
          <span class="ai-who">MunkeAI</span>
          <div class="ai-bubble ai-thinking">Thinking…</div>
        </div>
      </div>

      <p v-if="aiError" class="error ai-win-err">{{ aiError }}</p>

      <div class="ai-win-foot">
        <label class="ai-toggle" v-if="activeCharacter && !guestMode">
          <input type="checkbox" v-model="aiTailored" />
          <span>Tailor to <b>{{ activeCharName }}</b></span>
        </label>
        <span v-else class="muted small ai-win-hint">
          Pick your character for tailored answers
        </span>
      </div>

      <form class="ai-form" @submit.prevent="sendAI">
        <div class="ai-input-wrap">
          <textarea v-model="aiInput" rows="1"
                    ref="aiInput"
                    placeholder="Ask MunkeAI… (Enter to send)"
                    :disabled="aiLoading"
                    @input="onAIInput"
                    @keydown="onAIKeydown"
                    @keydown.enter.exact.prevent="sendAI"
                    @blur="closeAISuggest"></textarea>
          <!-- item / quest autocomplete -->
          <ul v-if="aiSuggest.length" class="ai-suggest-list">
            <li v-for="(s, i) in aiSuggest" :key="s.kind + s.name"
                class="ai-suggest-item" :class="{ active: i === aiSuggestIdx }"
                @mousedown.prevent="pickAISuggest(s)">
              <span class="ai-sg-ico">{{ s.kind === 'quest' ? '❗' : '📦' }}</span>
              <span class="ai-sg-name">{{ s.name }}</span>
              <span class="ai-sg-sub">{{ s.sub }}</span>
            </li>
          </ul>
        </div>
        <button type="submit" :disabled="aiLoading || !aiInput.trim()">
          {{ aiLoading ? '…' : 'Send' }}
        </button>
      </form>
    </div>

    <footer>
      <span>
        MunkeHub v{{ webVersion }}
        <template v-if="apiVersion"> · API v{{ apiVersion }}</template>
        — private hall of Munkeklubben • WoW: Forever
      </span>
    </footer>
  </div>
</template>

<script>
import { api, WEB_VERSION, probeHelperToken, probeHelperStatus, helperStatusApi, takeTokenFromHash } from "./api";
import { CHANGELOG } from "./changelog";
import { GUIDES } from "./guides";
import { RECIPES } from "./recipes";
import { GUIDES_EXTRA } from "./guides-extra";

// WoW class colours — iconic, instantly readable for players
const CLASS_COLORS = {
  warrior: "#C79C6E",
  paladin: "#F58CBA",
  hunter: "#AAD372",
  rogue: "#FFF569",
  priest: "#FFFFFF",
  deathknight: "#C41E3A",
  shaman: "#0070DE",
  mage: "#69CCF0",
  warlock: "#9482C9",
  monk: "#00FF98",
  druid: "#FF7D0A",
  demonhunter: "#A330C9",
  evoker: "#33937F",
};

// WoW character-sheet slot order (classic paper doll):
// left column top→bottom, bottom row right→left, right column top→bottom.
const PD_LEFT = ["Head", "Neck", "Shoulder", "Back", "Chest", "Shirt", "Tabard", "Wrist"];
const PD_RIGHT = ["Hands", "Waist", "Legs", "Feet", "Ring1", "Ring2", "Trinket1", "Trinket2"];
// displayed left→right = reverse of the requested right→left order
const PD_BOTTOM = ["Ranged", "OffHand", "MainHand"];

// Class icon texture fileIDs (from the Forever client — served by
// foreverdb.net through our icon endpoint). Used when no spec icon exists.
const CLASS_ICON_FID = {
  warrior: 626008,
  paladin: 626003,
  hunter: 626000,
  rogue: 626005,
  priest: 626004,
  shaman: 626006,
  mage: 626001,
  warlock: 626007,
  druid: 625999,
};

// 3D viewer state lives OUTSIDE Vue's reactivity: WebGL objects must never
// be proxied. VIEWER_SCRIPT memoizes the (large) viewer script load.
let VIEWER_SCRIPT = null;
const VIEWERS = {};

// Guides progress (tier checkboxes) — per-browser, no account needed.
function loadGuideProgress() {
  try {
    return JSON.parse(localStorage.getItem("munkehub_guide_progress")) || {};
  } catch {
    return {}
  }
}

// Quest ids last seen per character — powers the "NEW" badge on the Quests tab.
function loadSeenQuests() {
  try {
    return JSON.parse(localStorage.getItem("munkehub_seen_quests")) || {};
  } catch {
    return {};
  }
}
function saveSeenQuests(map) {
  try {
    localStorage.setItem("munkehub_seen_quests", JSON.stringify(map));
  } catch {
    /* private mode / quota — badges just won't persist */
  }
}

export default {
  name: "App",
  data() {
    return {
      PD_LEFT,
      PD_RIGHT,
      PD_BOTTOM,
      renderFailed: {},
      // char id -> 'loading' | 'ready' | 'static' (3D viewer state)
      viewerState: {},
      // char id -> 'char' | 'talents' (sub-tab inside the detail panel)
      sheetTab: {},
      // char id -> {layout, talents} | {error} | {loading} (talents tab data)
      talentData: {},
      tab: "roster",
      openRow: null,
      // roster sort + filter
      sortKey: "level",
      sortDir: -1, // 1 = ascending, -1 = descending
      rosterQuery: "",
      rosterClass: "",
      rosterOnlineOnly: false,
      copiedRoster: false,
      presenceTimer: null,
      pulseTimer: null,
      stats: null,
      guild: null,
      webVersion: WEB_VERSION,
      apiVersion: "",
      changelog: CHANGELOG,
      guides: [...GUIDES, ...GUIDES_EXTRA],
      // selected profession in the Guides tab (rail selector)
      guideSel: "cooking",
      // Guides tab — live market data (loaded per selected guide)
      guidePrices: null, // item_id -> {min, avg7, units, sold24h}
      guideBags: null, // item_id -> {n, chars} (merged guild bag scans)
      guideProgress: loadGuideProgress(), // guideId -> [tier ranges done]
      // recipe list (searchable learned/unlearned per profession)
      recipeQuery: "", // search box text
      recipeFilter: "all", // all | known | missing
      learnedIds: null, // Set of learned recipe spell IDs (selected char)
      learnedLoading: false,
      // presence: name -> {online, last_seen} (helper heartbeats)
      presence: {},
      // Guild Board: crafting orders + events
      board: null, // {orders: [], events: []}
      boardTab: "orders",
      boardError: "",
      // raid roles for event sign-ups (stored per RSVP on the API)
      raidRoles: [
        { key: "tank", name: "Tank", icon: "🛡" },
        { key: "heal", name: "Heal", icon: "💚" },
        { key: "dps", name: "DPS", icon: "⚔" },
      ],
      newOrder: { item_name: "", qty: 1, wanted_by: "", note: "" },
      newEvent: { title: "", when_text: "", note: "" },
      rsvpName: localStorage.getItem("munkehub_rsvp_name") || "",
      // --- Roleplay tab ---
      rp: null, // {profiles, journals, scenes, lore}
      rpMe: null, // {token_id, characters, profiles} — who I am (member token)
      rpTab: "profiles", // profiles | journals | scenes | lore
      rpError: "",
      rpProfile: { character: "", summary: "", backstory: "", appearance: "", personality: "", rp_rules: "" },
      rpJournal: { character: "", title: "", body: "" },
      rpScene: { title: "", participants: "", when_text: "", location: "", body: "" },
      rpLore: { title: "", category: "Places", body: "" },
      rpLoreEditing: false,
      rpLoreCats: ["Places", "Factions", "People", "Events", "Bestiary", "General"],
      rpSuggesting: {}, // field -> true while the AI call is in flight
      rpSuggestErr: "", // last AI suggestion failure
      rpDrafting: false, // full-profile AI draft in flight
      rpDraft: null, // {summary, backstory, appearance, personality, rp_rules} preview
      // --- AI RP coach ---
      coachCharacter: "",
      coachQuestion: "",
      coachLoading: false,
      coachError: "",
      coachResult: null, // {reply, suggestions, tip, chat_lines}
      chatlogLines: [], // my own recent in-game chat (private)
      // item detail popup (7-day chart + price facts)
      itemPopup: null, // {id, name, price, points}
      // global header search (items, recipes, NPCs, quests, characters)
      globalQuery: "",
      globalFocused: false,
      // Quest Helper tab
      questName: "", // selected character (first roster char by default)
      quests: null, // {name, level, quests: [...], updated_at}
      questError: "",
      questAdvice: null, // {summary, next, turn_in, do_now, avoid}
      questAdviceLoading: false,
      questAdviceError: "",
      levelRoute: null, // leveling brackets for the selected char's level
      questSort: "smart", // smart (turn-in first, then by level) | log (raw order)
      seenQuests: loadSeenQuests(), // name -> [quest ids] last seen on the site
      newQuestIds: [], // ids new since the last visit (shown as NEW this session)
      lfmPosted: 0, // quest id we just posted an LFM for
      lfmFailed: 0, // quest id where the LFM post was rejected (bad token)
      questOverlap: null, // name -> [quest ids] shared with the selected char
      lfmJoinState: 0, // order id we just joined/left (flash feedback)
      // buy list cart (aggregated shopping list minus bags)
      cartOpen: false,
      // --- Auction House tab ---
      ahTab: "deals", // deals | sell | listings | crafting
      ahSummary: null,
      ahError: false,
      ahDeals: null,
      ahSales: null,
      ahSalesDays: "1",
      ahListings: null,
      ahQuery: "",
      ahCraft: null,
      ahCraftProf: "171",
      ahCraftProfs: [],
      ahStatus: null,
      // MunkeHub AI advisor
      ahAdvice: null,
      ahAdviceLoading: false,
      ahAdviceError: "",
      // price history + watchlist (⭐)
      ahWatch: [],
      ahHist: {}, // item_id -> [{t, min}] (7-day sparkline points)
      // money makers (flips + vendor snipes)
      ahFlips: [],
      ahSnipes: [],
      // farming table (guild professions × market)
      ahFarm: [],
      ahFarmProfs: [],
      // "only what WE can craft/farm" filter (Listings + Crafting chips)
      ahOnlyOurs: false,
      // my bags (addon → helper → API, valued against the market)
      ahBags: null,
      ahBagsName: "",
      ahBagsError: "",
      // crafting sort: "profit" (upstream default) | "roi" (profit × sold)
      ahCraftSort: "profit",
      // --- Craft Planner tab ---
      craftProf: "171",
      craftProfs: [],
      craftPlan: null,
      craftTalents: null,
      craftError: "",
      craftSort: "profit", // profit | margin | demand
      craftFilter: "", // "" | known | missing
      craftLoaded: false, // first plan request finished (render gate)
      craftNotice: "", // "N reagents queued" after a craft → buy list
      // --- Gold tab ---
      goldTab: "flips", // flips | movers | snipe | alerts | buy | ledger
      goldScan: null, // {items, scanned_at, age_seconds}
      goldFlips: [],
      goldCut: 0.05,
      goldFlipsLive: false, // flips repricing from the live in-game poll
      goldError: "",
      goldMovers: [],
      goldMoverInfo: "", // "from → to" when two scans exist
      goldNetWorth: null, // {gold, bags_value, buy_cost, total}
      goldLedgerStats: null, // {per_hour, best_day, avg_sale, hours}
      // flip filters (demand + minimum profit)
      goldMinProfit: 0, // gold, 0 = off
      goldDemandOnly: false, // hide sold_24h == 0
      goldAlerts: [],
      goldAlertItem: "",
      goldAlertTarget: "",
      goldBuy: [],
      goldBuyTotal: 0,
      goldBuyItem: "",
      goldBuyQty: "1",
      goldLedger: [],
      goldLedgerIncome: 0,
      goldLedgerExpense: 0,
      goldLedgerNet: 0,
      goldLedgerKind: "sale",
      goldLedgerItem: "",
      goldLedgerCopper: "",
      goldSnipe: [], // watched items under target, live first
      goldSnipeLive: false, // is the in-game poll fresh?
      goldAppraise: {}, // item_id -> {verdict, reason}
      goldLiveTimer: null, // auto-refresh while the Gold tab is open
      goldHealth: null, // {api, helper, ah}
      goldLoaded: false,
      // --- PvP tab ---
      pvp: null, // {leaderboard, kills, nemesis, prey, battlegrounds, zones, readiness, totals}
      pvpTab: "board", // board | kills | bgs | zones | ready
      pvpError: "",
      pvpLoaded: false,
      pvpMe: null, // my own record (member token)
      pvpTimer: null,
      guildError: false,
      announcements: null,
      annError: false,
      characters: null,
      charError: false,
      newTitle: "",
      newBody: "",
      postToken: localStorage.getItem("munkehub_token") || "",
      tokenSource: localStorage.getItem("munkehub_token") ? "saved" : "", // "" | "saved" | "helper"
      helperStatus: null, // live state from the local helper (127.0.0.1:4714/status)
      helperReported: null, // state the helper pushed to the API (works from anywhere)
      helperTimer: null,
      // --- who am I (site-wide identity) ---
      // The character this member plays. Stored on the token server-side and
      // mirrored in localStorage so the UI is instant on reload.
      activeCharacter: localStorage.getItem("munkehub_active_char") || "",
      // Guest = "just browsing": no character, no personalisation, no prompt.
      // Per-browser only (localStorage) — a guest choice should not follow you.
      guestMode: localStorage.getItem("munkehub_guest") === "1",
      // First-visit modal: shown once until a character or Guest is chosen.
      identityPrompt: false,
      activeSaving: false,
      // --- "Your character" dashboard (personalised roster panel) ---
      meDash: null, // {character, online, quests, next_quests, bags, ledger, ...}
      meDashError: "",
      meDashFor: "", // character name the current meDash belongs to
      pulse: [], // guild pulse feed [{kind, icon, actor, text, subject, ref, at}]
      pulseFilter: "all", // all | rp | board | news
      pulseSeenAt: "", // newest timestamp seen on the last visit (localStorage)
      // --- MunkeAI chat (floating window) ---
      aiOpen: false, // is the chat window open?
      aiUnread: 0, // replies that arrived while the window was closed
      aiMessages: [], // [{role:'user'|'assistant', content}]
      aiInput: "",
      aiLoading: false,
      aiError: "",
      aiStatus: null, // {configured, model}
      aiTailored: true, // include my character as context
      // Autocomplete: item/quest names as you type.
      aiSuggest: [], // [{name, kind, id, icon, quality, sub}]
      aiSuggestIdx: -1, // keyboard highlight
      aiSuggestTimer: null, // debounce
      aiSuggestFor: "", // the word the current suggestions belong to
      aiStarters: [
        "Where should I level next?",
        "What can the guild craft for me?",
        "How do I make gold at my level?",
        "What should I spend my talent points on?",
      ],
      posting: false,
      postError: "",
      postOk: false,
    };
  },
  async created() {
    // Auto-login, in priority order:
    //   1. a token the helper pushed in the URL fragment (#token=…) — this is
    //      the only path that works from the public guild link, because
    //      Chrome blocks a public HTTP page from fetching loopback.
    //   2. a token already saved in this browser (chosen on purpose).
    //   3. the loopback probe (works only when the site is on localhost).
    const hashToken = takeTokenFromHash();
    if (hashToken) {
      this.postToken = hashToken;
      this.tokenSource = "helper";
      localStorage.setItem("munkehub_token", hashToken);
    }
    if (!this.postToken) {
      const helperToken = await probeHelperToken();
      if (helperToken) {
        this.postToken = helperToken;
        this.tokenSource = "helper";
        localStorage.setItem("munkehub_token", helperToken);
      }
    }
    // Helper health: only reachable when the site is on localhost. Null means
    // "no helper here", which is normal for guild members on the public link.
    this.helperStatus = await probeHelperStatus();
    // keep it live: re-probe every 10s while the tab is visible
    this.helperTimer = setInterval(async () => {
      if (document.hidden) return;
      this.helperStatus = await probeHelperStatus();
      this.loadHelperReported();
    }, 10000);
    this.loadHelperReported();
    // Identify me from the token: my characters + my RP profiles.
    if (this.postToken) this.loadRPMe();
    try {
      this.guild = await api.guild();
    } catch {
      this.guildError = true;
    }
    try {
      this.announcements = await api.announcements();
    } catch {
      this.annError = true;
    }
    try {
      this.characters = await api.characters();
    } catch {
      this.charError = true;
    }
    try {
      this.stats = await api.stats();
    } catch {
      this.stats = null;
    }
    try {
      const h = await api.health();
      this.apiVersion = h.version || "";
    } catch {
      this.apiVersion = "?";
    }
    // Guides: merged bag scans ("we already have this") + default guide prices.
    this.loadGuideBags();
    this.loadGuideData();
    this.loadRecipes();
    // presence dots + Guild Board (presence refreshes every 30s for live dots)
    this.loadPresence();
    this.presenceTimer = setInterval(() => this.loadPresence(), 15000);
    this.loadBoard();
    this.loadPulse();
    this.startPulseLive();
    // Restore the "last visit" mark so the pulse can show what is new.
    try { this.pulseSeenAt = localStorage.getItem("munkehub_pulse_seen") || ""; } catch {}
    // Auction House: load the default section (deals) + overview + AI advice.
    this.loadAh();
    this.loadAdvice(false);
    this.loadWatch();
  },
  beforeUnmount() {
    if (this.presenceTimer) clearInterval(this.presenceTimer);
    if (this.helperTimer) clearInterval(this.helperTimer);
    if (this.pvpTimer) clearInterval(this.pvpTimer);
    this.stopPulseLive();
    this.stopGoldLive();
  },
  watch: {
    // Reload the personalised dashboard whenever the identity changes.
    activeCharacter() {
      this.loadMeDash();
    },
    guestMode() {
      this.loadMeDash();
    },
    // Leaving the Roster tab = "I have seen the pulse" — remember the newest
    // item so the next visit can highlight what arrived since.
    tab(newTab, oldTab) {
      if (oldTab === "roster" && newTab !== "roster") this.markPulseSeen();
      // Only poll the pulse while the Roster tab is on screen.
      if (newTab === "roster") this.startPulseLive();
      else this.stopPulseLive();
    },
  },
  computed: {
    // --- Helper badge ---------------------------------------------------
    // Prefer the local probe (instant, no token needed). Fall back to the
    // state the helper pushed to the API, which works from the public link.
    helperView() {
      if (this.helperStatus) return this.helperStatus;
      if (this.helperReported && this.helperReported.reported) return this.helperReported;
      return null;
    },
    // Short text under "Helper": last sync age, or the failure reason.
    helperBadgeSub() {
      const h = this.helperView;
      if (!h) return "";
      if (!h.last_sync_ok && h.last_error) return "sync failed";
      // prefer the poll age: it proves the helper is alive right now, even
      // when the game has not written a new payload yet
      const check = h.last_check_age_seconds;
      if (check !== undefined && check < 15) return "live";
      // the API report has no age field — derive it from the timestamp
      let s = h.last_sync_age_seconds;
      if (s === undefined && h.last_sync_at) {
        const t = this.parseServerTime(h.last_sync_at);
        if (!isNaN(t)) s = Math.max(0, Math.round((Date.now() - t) / 1000));
      }
      if (s === undefined) return "waiting for first sync";
      if (s < 60) return "synced " + s + "s ago";
      if (s < 3600) return "synced " + Math.floor(s / 60) + "m ago";
      return "synced " + Math.floor(s / 3600) + "h ago";
    },
    helperBadgeTitle() {
      const h = this.helperView;
      if (!h) return "";
      const lines = [
        "MunkeHub helper v" + h.version,
        "watching: " + (h.file || "?"),
        "API: " + (h.api || "?"),
        "syncs: " + (h.sync_count || 0),
      ];
      if (h.last_sync_at) lines.push("last sync: " + h.last_sync_at);
      if (h.last_error) {
        lines.push("last error (" + (h.last_error_endpoint || "?") + "): " + h.last_error);
      }
      if (this.helperReported && !this.helperStatus) {
        lines.push("reported via the API (not this PC)");
      }
      return lines.join("\n");
    },
    // --- Guild pulse ---------------------------------------------------
    // Filter chips: RP sources, Board sources, News. "all" shows everything.
    pulseFilters() {
      return [
        { key: "all", label: "All" },
        { key: "rp", label: "Roleplay" },
        { key: "board", label: "Board" },
        { key: "progress", label: "Progress" },
        { key: "news", label: "News" },
      ];
    },
    pulseShown() {
      if (this.pulseFilter === "all") return this.pulse;
      const groups = {
        rp: ["journal", "scene", "lore", "profile"],
        board: ["order", "lfm", "event"],
        news: ["announcement"],
        progress: ["levelup"],
      };
      const kinds = groups[this.pulseFilter] || [];
      return this.pulse.filter((p) => kinds.includes(p.kind));
    },
    // How many items are newer than the last visit (drives the "N new" pill).
    pulseNewCount() {
      if (!this.pulseSeenAt) return 0;
      const seen = this.parseServerTime(this.pulseSeenAt);
      if (!seen) return 0;
      return this.pulse.filter((p) => this.parseServerTime(p.at) > seen).length;
    },
    // Does the selected character already have a profile? (form title)
    profileExists() {
      if (!this.rp || !this.rpProfile.character) return false;
      return (this.rp.profiles || []).some((p) => p.character === this.rpProfile.character);
    },
    // Profile form options: only MY characters once /rp/me resolves
    // (falls back to the full roster before that — server enforces anyway).
    profileChars() {
      if (this.rpMe && this.rpMe.characters && this.rpMe.characters.length) {
        return this.rpMe.characters;
      }
      return this.characters || [];
    },
    // My characters, for the header identity picker. Empty until the token
    // resolves — the picker simply hides for visitors without a token.
    myCharacters() {
      return (this.rpMe && this.rpMe.characters) || [];
    },
    // Header picker value: "__guest__" when browsing as a guest, otherwise the
    // chosen character name. Setting it routes to the right handler.
    identityValue: {
      get() {
        return this.guestMode ? "__guest__" : this.activeCharacter;
      },
      set(v) {
        if (v === "__guest__") {
          this.chooseGuest();
        } else if (v) {
          this.chooseIdentity(v);
        }
      },
    },
    // The full roster row for the character I play (for the roster highlight).
    // Guests have no identity, so nothing is highlighted.
    activeCharRow() {
      if (this.guestMode || !this.activeCharacter) return null;
      return (this.characters || []).find((c) => c.name === this.activeCharacter) || null;
    },
    // Display name for the character I play. Falls back to the name from
    // /rp/me when the roster has not loaded yet, so the greeting and crest
    // never silently disappear.
    activeCharName() {
      if (this.guestMode || !this.activeCharacter) return "";
      if (this.activeCharRow) return this.fullName(this.activeCharRow);
      const mine = this.myCharacters.find((c) => c.name === this.activeCharacter);
      return mine ? this.fullName(mine) : this.activeCharacter;
    },
    // The character object used by the crest: roster row, else the /rp/me
    // entry (which has class/level but no spec icon).
    activeCharForCrest() {
      if (this.guestMode || !this.activeCharacter) return null;
      return this.activeCharRow ||
        this.myCharacters.find((c) => c.name === this.activeCharacter) || null;
    },
    // "Level 37 · Undead Priest · Shadow · 📍 Tirisfal Glades" — built as one
    // string so Vue's whitespace handling cannot glue words together.
    meMetaLine() {
      const c = this.activeCharRow;
      if (!c) return "";
      const parts = [`Level ${c.level}`];
      const raceClass = [c.race, c.class].filter(Boolean).join(" ");
      if (raceClass) parts.push(raceClass);
      if (c.spec) parts.push(c.spec);
      if (c.zone) parts.push("📍 " + c.zone);
      return parts.join(" · ");
    },
    // "Tailoring 225, Enchanting 5" — same reason as meMetaLine.
    meProfLine() {
      if (!this.meDash || !this.meDash.professions) return "";
      return this.meDash.professions
        .map((p) => (p.skill ? `${p.name} ${p.skill}` : p.name))
        .join(", ");
    },
    // Global header search — one box, every data source we have client-side.
    // Returns grouped results: {items, recipes, npcs, quests, characters}.
    globalResults() {
      const q = this.globalQuery.trim().toLowerCase();
      const empty = { items: [], recipes: [], npcs: [], quests: [], characters: [] };
      if (!q) return empty;
      const out = { items: [], recipes: [], npcs: [], quests: [], characters: [] };

      // Characters (roster) — name, race, class, spec, zone.
      (this.characters || []).forEach((c) => {
        const hay = [c.name, c.last_name, c.race, c.class, c.spec, c.zone]
          .join(" ").toLowerCase();
        if (hay.includes(q)) {
          out.characters.push({
            id: c.id, name: this.fullName(c),
            sub: `Lvl ${c.level || "?"} ${c.race || ""} ${c.class || ""}`.trim(),
          });
        }
      });

      // Recipes + items + NPCs/vendors (from recipes.js + guides).
      const seenItem = new Set();
      const seenNpc = new Set();
      Object.entries(RECIPES).forEach(([prof, set]) => {
        (set.r || []).forEach((r) => {
          // recipe name match
          if (r.n && r.n.toLowerCase().includes(q)) {
            out.recipes.push({
              id: r.id, name: r.n, prof,
              sub: (r.src || []).join(", ") || "recipe",
            });
          }
          // crafted item name match
          if (r.mk && r.n && !seenItem.has(r.mk) && r.n.toLowerCase().includes(q)) {
            seenItem.add(r.mk);
            out.items.push({ id: r.mk, name: r.n, sub: prof });
          }
          // reagent item matches (item name lookup)
          (r.rg || []).forEach(([id]) => {
            const nm = this.itemName(id);
            if (nm && nm.toLowerCase().includes(q) && !seenItem.has(id)) {
              seenItem.add(id);
              out.items.push({ id, name: nm, sub: `reagent · ${prof}` });
            }
          });
          // NPC / vendor / zone strings
          (r.where || []).forEach((w) => {
            if (w.toLowerCase().includes(q) && !seenNpc.has(w)) {
              seenNpc.add(w);
              out.npcs.push({ name: w, sub: prof });
            }
          });
        });
      });

      // Shopping-list items from guides (catches materials not in recipes).
      this.guides.forEach((g) => {
        (g.shopping || []).forEach((blk) => {
          (blk.items || []).forEach((it) => {
            if (it.name && it.name.toLowerCase().includes(q) && !seenItem.has(it.id)) {
              seenItem.add(it.id);
              out.items.push({ id: it.id, name: it.name, sub: g.name });
            }
          });
        });

        // Trainers & vendors — both guide shapes.
        const addNpc = (name, sub) => {
          name = (name || "").trim();
          if (name && name.toLowerCase().includes(q) && !seenNpc.has(name)) {
            seenNpc.add(name);
            out.npcs.push({ name, sub });
          }
        };
        const tr = g.trainers;
        if (tr && tr.sections) {
          // new shape: sections with lines / rows / notes
          tr.sections.forEach((sec) => {
            (sec.lines || []).forEach((l) => addNpc(l, g.name));
            (sec.rows || []).forEach((r) =>
              (r || []).forEach((cell) => addNpc(cell, g.name)));
            (sec.notes || []).forEach((n) => addNpc(n, g.name));
          });
        } else if (tr) {
          // old shape (cooking): alliance/horde basic+expert, artisan
          ["alliance", "horde"].forEach((fac) => {
            ["basic", "expert"].forEach((tier) => {
              ((tr[fac] && tr[fac][tier]) || []).forEach((t) =>
                addNpc(t.name, `${g.name} · ${fac} ${tier}`));
            });
          });
          (tr.artisan || []).forEach((t) => addNpc(t.name, `${g.name} · artisan`));
        }
      });

      // Quests (only for the selected character, if loaded).
      (this.quests && this.quests.quests ? this.quests.quests : []).forEach((qq) => {
        const hay = [qq.title, qq.tag].join(" ").toLowerCase();
        if (hay.includes(q)) {
          out.quests.push({ id: qq.id, name: qq.title, sub: `Lvl ${qq.level || "?"}` });
        }
      });

      // cap each group so the dropdown stays small
      const cap = (arr, n) => arr.slice(0, n);
      out.items = cap(out.items, 8);
      out.recipes = cap(out.recipes, 6);
      out.npcs = cap(out.npcs, 8);
      out.quests = cap(out.quests, 5);
      out.characters = cap(out.characters, 5);
      return out;
    },
    globalCount() {
      const r = this.globalResults;
      return r.items.length + r.recipes.length + r.npcs.length +
        r.quests.length + r.characters.length;
    },
    // Guides tab: only the profession picked in the chip selector shows.
    visibleGuides() {
      return this.guides.filter((g) => g.id === this.guideSel);
    },
    // Auction House sections (chip selector).
    ahSections() {
      return [
        { id: "deals", name: "Deals" },
        { id: "sell", name: "Best to sell" },
        { id: "listings", name: "Listings" },
        { id: "crafting", name: "Crafting" },
        { id: "farm", name: "Farming" },
        { id: "money", name: "Money makers" },
        { id: "bags", name: "My bags" },
        { id: "watch", name: `Watchlist${this.ahWatch.length ? " (" + this.ahWatch.length + ")" : ""}` },
      ];
    },
    // Gold tab sections.
    goldSections() {
      return [
        { id: "flips", name: "Live flips" },
        { id: "movers", name: `Movers${this.goldMovers.length ? " 📉" + this.goldMovers.length : ""}` },
        { id: "snipe", name: `Sniper${this.goldSnipeHits ? " 🎯" + this.goldSnipeHits : ""}` },
        { id: "alerts", name: `Alerts${this.goldAlerts.filter(a => a.hit).length ? " 🎯" + this.goldAlerts.filter(a => a.hit).length : ""}` },
        { id: "buy", name: `Buy list${this.goldBuy.length ? " (" + this.goldBuy.filter(b => !b.done).length + ")" : ""}` },
        { id: "ledger", name: "Ledger" },
      ];
    },
    // PvP tab sections.
    pvpSections() {
      return [
        { id: "board", name: "Leaderboard" },
        { id: "kills", name: `Kill feed${this.pvpKills.length ? " (" + this.pvpKills.length + ")" : ""}` },
        { id: "bgs", name: `Battlegrounds${this.pvpBGStats.total ? " (" + this.pvpBGStats.total + ")" : ""}` },
        { id: "zones", name: "Zones" },
        { id: "ready", name: `Readiness${this.pvpReadiness.length ? " ⚠" + this.pvpReadiness.length : ""}` },
      ];
    },
    pvpTotals() {
      return (this.pvp && this.pvp.totals) || null;
    },
    pvpKills() {
      return (this.pvp && this.pvp.kills) || [];
    },
    pvpLeaderboard() {
      return (this.pvp && this.pvp.leaderboard) || [];
    },
    pvpNemesis() {
      return (this.pvp && this.pvp.nemesis) || [];
    },
    pvpPrey() {
      return (this.pvp && this.pvp.prey) || [];
    },
    pvpBattlegrounds() {
      return (this.pvp && this.pvp.battlegrounds) || [];
    },
    pvpZones() {
      return (this.pvp && this.pvp.zones) || [];
    },
    pvpReadiness() {
      return (this.pvp && this.pvp.readiness) || [];
    },
    // Battleground win/loss summary across every recorded match.
    pvpBGStats() {
      const rows = this.pvpBattlegrounds;
      let wins = 0, losses = 0, kb = 0, deaths = 0;
      for (const b of rows) {
        if (b.result === "win") wins++; else losses++;
        kb += b.kb || 0;
        deaths += b.deaths || 0;
      }
      return {
        total: rows.length, wins, losses, kb, deaths,
        winPct: rows.length ? Math.round((wins / rows.length) * 100) : 0,
      };
    },
    // Biggest zone by total activity (for the heatmap bar widths).
    pvpZoneMax() {
      return this.pvpZones.reduce((m, z) => Math.max(m, (z.kills || 0) + (z.deaths || 0)), 1);
    },
    // Flips after the demand + minimum-profit filters.
    goldFlipRows() {
      let rows = this.goldFlips || [];
      if (this.goldDemandOnly) rows = rows.filter((f) => (f.sold_24h || 0) > 0);
      if (this.goldMinProfit > 0) {
        rows = rows.filter((f) => (f.profit_each || 0) >= this.goldMinProfit * 10000);
      }
      return rows;
    },
    // Sniper: how many watched items are at/under target right now.
    goldSnipeHits() {
      return (this.goldSnipe || []).filter((s) => s.hit).length;
    },
    // Seconds until the server lets us scan again (15 min from the scan).
    goldScanWait() {
      if (!this.goldScan || !this.goldScan.scanned_at) return 0;
      const t = new Date(this.goldScan.scanned_at).getTime();
      if (!t) return 0;
      const wait = 900 - Math.round((Date.now() - t) / 1000);
      return wait > 0 ? wait : 0;
    },
    goldScanWaitText() {
      const w = this.goldScanWait;
      if (!w) return "";
      return `${Math.floor(w / 60)}:${String(w % 60).padStart(2, "0")}`;
    },
    // Watched items currently listed as deals → nav badge count.
    watchDealsCount() {
      return this.ahWatch.filter((w) => w.in_deals).length;
    },
    // Subclasses the guild can farm/consume (same mapping as the API).
    ourSubclasses() {
      const map = {
        herbalism: "Herb",
        mining: "Metal & Stone",
        skinning: "Leather",
        fishing: "Cooking",
        cooking: "Cooking",
        tailoring: "Cloth",
      };
      const set = new Set();
      this.guildProfs.forEach((p) => {
        const s = map[p.toLowerCase()];
        if (s) set.add(s);
      });
      return set;
    },
    // "Only what WE can craft/farm" filter for Listings.
    ahListingRows() {
      let rows = this.ahListings && this.ahListings.items ? this.ahListings.items : [];
      if (this.ahOnlyOurs && this.ourSubclasses.size) {
        rows = rows.filter((i) => this.ourSubclasses.has(i.subclass_name));
      }
      return rows;
    },
    // Set of watched item ids — for the ★ state in every table.
    watchSet() {
      return new Set(this.ahWatch.map((w) => w.item_id));
    },
    ahDealRows() {
      return (this.ahDeals && this.ahDeals.items ? this.ahDeals.items : []).slice(0, 50);
    },
    ahSalesItems() {
      return (this.ahSales && this.ahSales.items ? this.ahSales.items : []).slice(0, 50);
    },
    ahCraftRows() {
      return (this.ahCraft && this.ahCraft.recipes ? this.ahCraft.recipes : []).slice(0, 50);
    },
    // Profession chips: filtered to the guild's own professions when the
    // "only ours" toggle is on (recipes are per-profession, so the filter
    // lives on the selector, not the rows).
    ahCraftChipProfs() {
      if (!this.ahOnlyOurs || !this.guildProfs.length) return this.ahCraftProfs;
      const ours = new Set(this.guildProfs.map((p) => p.toLowerCase()));
      return this.ahCraftProfs.filter((p) => ours.has(String(p.name).toLowerCase()));
    },
    // total units available across all vendor snipes (for the "All" column)
    ahSnipesUnits() {
      return this.ahSnipes.reduce((n, s) => n + (s.units || 0), 0);
    },
    // Union of every roster character's professions (synced by the addon).
    guildProfs() {
      const set = new Set();
      (this.characters || []).forEach((c) => {
        (c.professions || "").split(",").forEach((p) => {
          p = p.trim();
          if (p) set.add(p);
        });
      });
      return [...set].sort();
    },
    // Epic mount fund progress (guild gold vs goal, from /stats).
    mountPct() {
      if (!this.stats || !this.stats.mount_goal) return 0;
      return Math.min(100, Math.round((this.stats.total_gold / this.stats.mount_goal) * 100));
    },
    // Names currently in game (helper heartbeats < 3 min old).
    onlineSet() {
      const s = new Set();
      Object.entries(this.presence || {}).forEach(([name, p]) => {
        if (p && p.online) s.add(name);
      });
      return s;
    },
    // Roster characters in game right now (highest level first).
    onlineChars() {
      return (this.characters || [])
        .filter((c) => this.isOnline(c.name))
        .sort((a, b) => (b.level || 0) - (a.level || 0));
    },
    onlineCount() {
      return this.onlineChars.length;
    },
    // Total guild /played + mains vs alts (main = top-level char per account).
    activity() {
      const chars = this.characters || [];
      if (!chars.length) return null;
      const totalSec = chars.reduce((n, c) => n + (c.played || 0), 0);
      const best = {};
      chars.forEach((c) => {
        const k = c.token_id || c.id;
        if (!best[k] || (c.level || 0) > best[k].level) best[k] = c;
      });
      const mains = Object.keys(best).length;
      return { hours: Math.round(totalSec / 3600), mains, alts: chars.length - mains };
    },
    // 🥇🥈🥉 for the three highest item levels.
    ilvlRanks() {
      const sorted = [...(this.characters || [])].sort(
        (a, b) => (b.ilvl || 0) - (a.ilvl || 0)
      );
      const m = {};
      ["🥇", "🥈", "🥉"].forEach((e, i) => {
        if (sorted[i]) m[sorted[i].id] = e;
      });
      return m;
    },
    // --- Quest tab: smart order + level-up ETA ----------------------------
    // Turn-ins first, then ready quests, then the rest by level (closest fit).
    sortedQuests() {
      if (!this.quests || !this.quests.quests) return [];
      const list = [...this.quests.quests];
      if (this.questSort === "log") return list;
      const rank = (q) => (q.complete ? 0 : q.failed ? 3 : 1);
      return list.sort((a, b) =>
        rank(a) - rank(b) ||
        Math.abs(a.level - this.quests.level) - Math.abs(b.level - this.quests.level) ||
        b.level - a.level
      );
    },
    // Level-up ETA: remaining XP, quest count from real quest rewards, rough hours.
    etaInfo() {
      const q = this.quests;
      if (!q || !q.xp_max || q.xp_max <= 0 || q.level >= 60) return null;
      const remaining = Math.max(0, q.xp_max - q.xp);
      const doable = (q.quests || []).filter(
        (x) => !x.complete && !x.failed && x.xp_reward > 0
      );
      const logXp = doable.reduce((s, x) => s + x.xp_reward, 0);
      const avg = doable.length ? Math.round(logXp / doable.length) : 0;
      return {
        remaining,
        logXp,
        questsNeeded: avg > 0 ? Math.max(1, Math.ceil(remaining / avg)) : 0,
        hours: Math.max(1, Math.round(remaining / 12000)), // ~12k XP/h questing, rough
      };
    },
    // Sortable roster columns.
    rosterCols() {
      return [
        { key: "name", label: "Character" },
        { key: "race", label: "Race" },
        { key: "class", label: "Class" },
        { key: "level", label: "Lvl" },
        { key: "ilvl", label: "iLvl" },
        { key: "gold", label: "Gold" },
        { key: "profs", label: "Professions" },
        { key: "updated", label: "Updated" },
      ];
    },
    // Filtered + sorted roster rows (search, class, online-only).
    rosterRows() {
      let rows = [...(this.characters || [])];
      const q = this.rosterQuery.toLowerCase();
      if (q) {
        rows = rows.filter((c) =>
          [c.name, c.last_name, c.race, c.class, c.spec, c.zone]
            .join(" ")
            .toLowerCase()
            .includes(q)
        );
      }
      if (this.rosterClass) rows = rows.filter((c) => c.class === this.rosterClass);
      if (this.rosterOnlineOnly) rows = rows.filter((c) => this.isOnline(c.name));
      const key = this.sortKey;
      const dir = this.sortDir;
      const val = (c) => {
        switch (key) {
          case "name": return this.fullName(c).toLowerCase();
          case "race": return (c.race || "").toLowerCase();
          case "class": return (c.class || "").toLowerCase();
          case "profs": return (c.prof_levels || "").toLowerCase();
          case "level": return c.level || 0;
          case "ilvl": return c.ilvl || 0;
          case "gold": return c.gold || 0;
          case "updated": return new Date(c.updated_at).getTime() || 0;
          default: return 0;
        }
      };
      return rows.sort((a, b) => {
        const x = val(a);
        const y = val(b);
        return (x < y ? -1 : x > y ? 1 : 0) * dir;
      });
    },
    // Quest Helper: quest log of the selected character.
    // (quests is loaded on tab open — see loadQuests)
    // Best skill level for the selected guide's profession (any character).
    guideSkill() {
      const g = this.guides.find((x) => x.id === this.guideSel);
      if (!g) return null;
      const want = g.name.toLowerCase();
      let best = null;
      (this.characters || []).forEach((c) => {
        (c.prof_levels || "").split(",").forEach((pair) => {
          const [pname, lvl] = pair.split(":");
          if (!pname || !lvl) return;
          if (pname.trim().toLowerCase() !== want) return;
          const n = parseInt(lvl, 10) || 0;
          if (!best || n > best.level) best = { name: c.name, level: n };
        });
      });
      return best;
    },
    // Buy list cart: every shopping tier aggregated, minus what's in bags.
    // `from` = only tiers starting at/after this skill (for "cost to 300").
    buyCart() {
      const g = this.guides.find((x) => x.id === this.guideSel);
      if (!g || !g.shopping) return null;
      const skill = this.guideSkill ? this.guideSkill.level : 0;
      const agg = new Map(); // id -> {name, qty, id}
      let remaining = 0;
      g.shopping.forEach((s) => {
        const start = parseInt(String(s.range).match(/\d+/)?.[0] || "0", 10);
        const fromHere = start >= skill;
        (s.items || []).forEach((it) => {
          if (!it.id) return;
          const cur = agg.get(it.id) || { id: it.id, name: it.name, qty: 0 };
          cur.qty += this.qtyNum(it.qty);
          agg.set(it.id, cur);
          if (fromHere) {
            const p = this.priceOf(it.id);
            const have = this.haveOf(it.id);
            const need = Math.max(0, this.qtyNum(it.qty) - (have ? have.n : 0));
            if (p) remaining += p.min * need;
          }
        });
      });
      const rows = [];
      let total = 0;
      let missing = 0;
      agg.forEach((it) => {
        const have = this.haveOf(it.id);
        const need = Math.max(0, it.qty - (have ? have.n : 0));
        const p = this.priceOf(it.id);
        const cost = p ? p.min * need : 0;
        if (!p) missing++;
        total += cost;
        rows.push({ ...it, have: have ? have.n : 0, need, cost, price: p ? p.min : 0, priced: !!p });
      });
      rows.sort((a, b) => b.cost - a.cost);
      return { rows, total, missing, remaining };
    },
  },
  methods: {
    // SQLite stores timestamps as "YYYY-MM-DD HH:MM:SS" in UTC, but JS parses
    // a bare string like that as LOCAL time — which made every "x ago" wrong
    // by the timezone offset. Normalise to RFC3339 (append Z) before parsing.
    // RFC3339 strings (already ending in Z or ±hh:mm) pass through untouched.
    parseServerTime(iso) {
      if (!iso) return NaN;
      const s = String(iso);
      const bare = /^\d{4}-\d{2}-\d{2}[ T]\d{2}:\d{2}:\d{2}$/.test(s);
      return new Date(bare ? s.replace(" ", "T") + "Z" : s).getTime();
    },
    formatDate(iso) {
      if (!iso) return "";
      const t = this.parseServerTime(iso);
      return isNaN(t) ? "" : new Date(t).toLocaleString();
    },
    // Helper health reported through the API (H2). Works from the public link
    // too, because the helper pushes its state to the server.
    async loadHelperReported() {
      if (!this.postToken) { this.helperReported = null; return; }
      try {
        const r = await helperStatusApi(this.postToken);
        this.helperReported = r && r.reported ? r : null;
      } catch {
        this.helperReported = null;
      }
    },
    // --- Guild pulse ---------------------------------------------------
    // Merged "what has the guild been doing" feed. Public, cheap, and
    // derived server-side from tables that already exist.
    async loadPulse() {
      try {
        const d = await api.activity(20);
        this.pulse = (d && d.items) || [];
      } catch {
        this.pulse = [];
      }
    },
    // Poll the pulse every 60s while the Roster tab is visible, so the feed
    // stays live without a manual refresh. Cheap: one small public query.
    startPulseLive() {
      this.stopPulseLive();
      this.pulseTimer = setInterval(() => {
        if (this.tab === "roster" && !document.hidden) this.loadPulse();
      }, 20000);
    },
    stopPulseLive() {
      if (this.pulseTimer) { clearInterval(this.pulseTimer); this.pulseTimer = null; }
    },
    // Is this item newer than the last visit? (highlight + "N new" pill)
    isPulseNew(p) {
      if (!this.pulseSeenAt) return false;
      const seen = this.parseServerTime(this.pulseSeenAt);
      return !!seen && this.parseServerTime(p.at) > seen;
    },
    // Remember "now" as the last-seen mark, so the next visit can show what
    // is new. Called when the member leaves the Roster tab.
    markPulseSeen() {
      if (!this.pulse.length) return;
      const newest = this.pulse[0].at;
      if (!newest) return;
      this.pulseSeenAt = newest;
      try { localStorage.setItem("munkehub_pulse_seen", newest); } catch {}
    },
    // Where a pulse item lives — used for the tooltip.
    pulseWhere(p) {
      switch (p.kind) {
        case "journal": return "Roleplay → Journals";
        case "scene": return "Roleplay → Scenes";
        case "lore": return "Roleplay → Lore";
        case "profile": return "Roleplay → Characters";
        case "order": return "Guild Board → Crafting Orders";
        case "lfm": return "Guild Board → Looking for group";
        case "event": return "Guild Board → Events";
        case "announcement": return "Announcements";
        case "levelup": return "Guild Roster";
        default: return "the site";
      }
    },
    // Jump from a pulse row to the thing it describes: switch tab, select the
    // right sub-tab, load the data, then scroll the matching card into view.
    async openPulse(p) {
      const rpKinds = { journal: "journals", scene: "scenes", lore: "lore", profile: "profiles" };
      const boardKinds = { order: "orders", lfm: "lfm", event: "events" };

      if (rpKinds[p.kind]) {
        this.tab = "roleplay";
        this.rpTab = rpKinds[p.kind];
        if (!this.rp) await this.loadRP();
      } else if (boardKinds[p.kind]) {
        this.tab = "board";
        this.boardTab = boardKinds[p.kind];
        if (!this.board) await this.loadBoard();
      } else if (p.kind === "announcement") {
        this.tab = "news";
      } else if (p.kind === "levelup") {
        // Level-ups live on the roster: scroll to that character's row.
        // The row text starts with the expand chevron + online dot, so match
        // on the character name appearing anywhere in the first cell.
        this.tab = "roster";
        this.$nextTick(() => {
          const row = [...document.querySelectorAll("tr.clickable")]
            .find((tr) => (tr.querySelector(".char-name")?.innerText || "").includes(p.actor));
          if (row) {
            row.scrollIntoView({ behavior: "smooth", block: "center" });
            row.classList.add("pulse-flash");
            setTimeout(() => row.classList.remove("pulse-flash"), 1600);
          }
        });
        return;
      } else {
        return;
      }
      // Let Vue render the target tab, then scroll to the matching card.
      this.$nextTick(() => {
        const el = document.querySelector(`[data-pulse-ref="${p.kind}:${p.ref}"]`);
        if (el) {
          el.scrollIntoView({ behavior: "smooth", block: "center" });
          el.classList.add("pulse-flash");
          setTimeout(() => el.classList.remove("pulse-flash"), 1600);
        }
      });
    },
    // --- Auction House -------------------------------------------------
    async loadAh() {
      try {
        this.ahSummary = await api.ahSummary();
        this.ahDeals = await api.ahDeals();
        this.ahStatus = await api.ahStatus().catch(() => null);
        this.ahError = false;
        // sparklines for the deals table (one batched request)
        this.loadHistory(this.ahDealRows.map((d) => d.item_id));
      } catch {
        this.ahError = true;
      }
    },
    selectAhSection(id) {
      this.ahTab = id;
      if (id === "sell" && !this.ahSales) this.loadSales("1");
      if (id === "listings" && !this.ahListings) this.searchListings();
      if (id === "crafting" && !this.ahCraft) this.loadCrafting(this.ahCraftProf);
      if (id === "money" && !this.ahFlips.length && !this.ahSnipes.length) this.loadMoney();
      if (id === "farm" && !this.ahFarm.length) this.loadFarm();
      if (id === "bags" && !this.ahBags) {
        this.ahBagsName = this.ahBagsName ||
          (!this.guestMode && this.activeCharacter) ||
          (this.characters[0] && this.characters[0].name) || "";
        this.loadBags();
      }
      if (id === "watch") this.loadWatch();
    },
    // Bag contents valued against the market (needs addon + helper running).
    async loadBags() {
      this.ahBagsError = "";
      this.ahBags = null;
      if (!this.ahBagsName) {
        this.ahBagsError = "No character selected.";
        return;
      }
      try {
        this.ahBags = await api.ahBags(this.ahBagsName);
      } catch (e) {
        this.ahBags = null;
        this.ahBagsError = String(e.message || e).includes("404")
          ? "No bag data yet — /reload in-game, then wait for the helper to sync."
          : "Could not load bags — try again.";
      }
    },
    // Farming table: guild professions × market (server ranks by market/day).
    async loadFarm() {
      try {
        const res = await api.ahFarming();
        this.ahFarm = res.items || [];
        this.ahFarmProfs = res.professions || [];
      } catch {
        this.ahFarm = [];
      }
    },
    // Zone hints per subclass — from the guides' leveling routes (frontend).
    farmZones(subclass) {
      // cloth drops from humanoids — no gathering route exists
      if (subclass === "Cloth") return "Humanoid mobs (dungeons, quests)";
      const guideId = {
        Herb: "herbalism",
        "Metal & Stone": "mining",
        Leather: "skinning",
        Cooking: "fishing",
      }[subclass];
      const g = this.guides.find((x) => x.id === guideId);
      if (!g || !g.gathering || !g.gathering.length) return "—";
      // last tier = endgame zones (where the valuable stuff drops)
      const last = g.gathering[g.gathering.length - 1];
      const zones = (last.zones || []).map((z) => (Array.isArray(z) ? z[0] : z)).filter(Boolean);
      return zones.slice(0, 3).join(", ") || "—";
    },
    // Money makers: flips + vendor snipes (two parallel calls, no cache needed).
    async loadMoney() {
      try {
        const [flips, snipes] = await Promise.all([api.ahFlips(), api.ahVendorSnipes()]);
        this.ahFlips = flips.items || [];
        this.ahSnipes = snipes.items || [];
      } catch {
        this.ahFlips = [];
        this.ahSnipes = [];
      }
    },
    // --- price history + watchlist ------------------------------------
    // One batched request for up to 60 sparklines (server downsamples to 40).
    async loadHistory(ids) {
      const missing = ids.filter((id) => !this.ahHist[id]);
      if (!missing.length) return;
      try {
        const res = await api.ahHistory(missing.slice(0, 60));
        this.ahHist = { ...this.ahHist, ...res.points };
      } catch {
        /* sparklines are decoration — no error state needed */
      }
    },
    async loadWatch() {
      try {
        const res = await api.ahWatchlist();
        this.ahWatch = res.items || [];
      } catch {
        this.ahWatch = [];
      }
    },
    async toggleWatch(id) {
      const watched = this.watchSet.has(id);
      try {
        if (watched) {
          await api.ahWatchRemove(id);
          this.ahWatch = this.ahWatch.filter((w) => w.item_id !== id);
        } else {
          await api.ahWatchAdd(id);
          await this.loadWatch();
        }
      } catch {
        /* friends-only site — ignore, next load resyncs */
      }
    },
    // Larger sparkline for the item popup (300×60 viewBox).
    popupSpark(points) {
      if (!points || points.length < 2) return "";
      const mins = points.map((p) => p.min);
      const lo = Math.min(...mins);
      const hi = Math.max(...mins);
      const span = hi - lo || 1;
      return points
        .map((p, i) => {
          const x = (i / (points.length - 1)) * 300;
          const y = 56 - ((p.min - lo) / span) * 52;
          return `${x.toFixed(1)},${y.toFixed(1)}`;
        })
        .join(" ");
    },
    // Sparkline polyline points from [{t, min}] — flat line when no history.
    sparkPath(points) {
      if (!points || points.length < 2) return "0,9 60,9";
      const mins = points.map((p) => p.min);
      const lo = Math.min(...mins);
      const hi = Math.max(...mins);
      const span = hi - lo || 1;
      return points
        .map((p, i) => {
          const x = (i / (points.length - 1)) * 60;
          const y = 17 - ((p.min - lo) / span) * 16;
          return `${x.toFixed(1)},${y.toFixed(1)}`;
        })
        .join(" ");
    },
    async loadSales(days) {
      this.ahSalesDays = days;
      try {
        this.ahSales = await api.ahSales(days);
      } catch {
        this.ahSales = null;
      }
    },
    // MunkeHub AI advisor — cached 6h server-side; refresh=1 forces a new call.
    async loadAdvice(refresh) {
      this.ahAdviceLoading = true;
      this.ahAdviceError = "";
      try {
        this.ahAdvice = await api.ahAdvice(refresh);
      } catch (e) {
        this.ahAdviceError =
          String(e.message || e).includes("503")
            ? "AI advisor not configured yet (server is missing its key)."
            : "AI advisor unavailable right now — try Refresh.";
      } finally {
        this.ahAdviceLoading = false;
      }
    },
    async searchListings() {
      try {
        this.ahListings = await api.ahListings(this.ahQuery, 1, 50);
        this.loadHistory(this.ahListingRows.map((i) => i.id));
      } catch {
        this.ahListings = null;
      }
    },
    async loadCrafting(prof) {
      this.ahCraftProf = prof;
      try {
        this.ahCraft = await api.ahCrafting(prof, this.ahCraftSort);
        if (!this.ahCraftProfs.length && this.ahCraft.professions) {
          this.ahCraftProfs = this.ahCraft.professions;
        }
      } catch {
        this.ahCraft = null;
      }
    },
    // Toggle crafting sort: raw profit vs profit × sold/24h (real demand).
    setCraftSort(s) {
      if (this.ahCraftSort === s) return;
      this.ahCraftSort = s;
      this.loadCrafting(this.ahCraftProf);
    },
    // --- Craft Planner ---------------------------------------------------
    async loadCraftPlan(prof) {
      if (prof) this.craftProf = prof;
      const name =
        this.questName || (this.characters[0] && this.characters[0].name) || "";
      this.craftError = "";
      this.craftLoaded = false;
      try {
        const [plan, talents] = await Promise.all([
          api.craftPlan(this.craftProf, name, this.craftSort, this.craftFilter),
          api.craftTalents(name),
        ]);
        this.craftPlan = plan;
        this.craftTalents = (talents && talents.talents) || [];
        if (!this.craftProfs.length) {
          this.craftProfs = [
            { id: 171, name: "Alchemy" },
            { id: 164, name: "Blacksmithing" },
            { id: 185, name: "Cooking" },
            { id: 333, name: "Enchanting" },
            { id: 202, name: "Engineering" },
            { id: 129, name: "First Aid" },
            { id: 356, name: "Fishing" },
            { id: 182, name: "Herbalism" },
            { id: 165, name: "Leatherworking" },
            { id: 186, name: "Mining" },
            { id: 393, name: "Skinning" },
            { id: 197, name: "Tailoring" },
          ];
        }
      } catch (e) {
        this.craftPlan = null;
        this.craftError = String(e.message || e).includes("503")
          ? "Auction data is not cached yet — the poller fills it within the hour."
          : "Could not load the craft plan.";
      } finally {
        this.craftLoaded = true;
      }
    },
    setCraftSort(s) {
      if (this.craftSort === s) return;
      this.craftSort = s;
      this.loadCraftPlan();
    },
    setCraftFilter(f) {
      if (this.craftFilter === f) return;
      this.craftFilter = f;
      this.loadCraftPlan();
    },
    // --- PvP tab ---------------------------------------------------------
    // One public call returns the whole page. Live mode re-pulls every 20s
    // while the tab is open so the kill feed stays fresh.
    async loadPvp() {
      this.pvpError = "";
      try {
        this.pvp = await api.pvp();
        this.pvpLoaded = true;
      } catch (e) {
        console.error("loadPvp failed:", e);
        if (!this.pvpLoaded) this.pvpError = "Could not load the PvP data.";
      }
      // my own record (needs a member token)
      if (this.postToken && this.activeCharacter) {
        try {
          this.pvpMe = await api.pvpMe(this.activeCharacter, this.postToken);
        } catch {
          this.pvpMe = null;
        }
      }
      this.startPvpLive();
    },
    startPvpLive() {
      this.stopPvpLive();
      this.pvpTimer = setInterval(() => {
        if (this.tab === "pvp" && !document.hidden) this.loadPvp();
      }, 20000);
    },
    stopPvpLive() {
      if (this.pvpTimer) { clearInterval(this.pvpTimer); this.pvpTimer = null; }
    },
    // Class colour for a leaderboard row (falls back to gold).
    pvpClassColor(cls) {
      return CLASS_COLORS[this.classSlug(cls)] || "var(--gold-bright)";
    },
    // --- Gold tab --------------------------------------------------------
    // Live mode: while the Gold tab is open, re-pull every 30s so flips /
    // movers / sniper stay fresh on the second monitor. The addon pushes
    // new scan + sniper prices every ~60s; this polls a bit faster so the
    // page never looks stale.
    startGoldLive() {
      this.stopGoldLive();
      this.goldLiveTimer = setInterval(() => {
        if (this.tab === "gold") this.loadGold(true);
      }, 15000);
    },
    stopGoldLive() {
      if (this.goldLiveTimer) {
        clearInterval(this.goldLiveTimer);
        this.goldLiveTimer = null;
      }
    },
    async loadGold(refresh) {
      this.goldError = "";
      try {
        const [scan, flips, alerts, buy, ledger, movers, worth, lstats, snipe, health] = await Promise.all([
          api.ahScanStatus().catch(() => null),
          api.ahLiveFlips().catch(() => null),
          api.goldAlerts().catch(() => null),
          api.goldBuyList().catch(() => null),
          api.goldLedger().catch(() => null),
          api.ahScanMovers().catch(() => null),
          api.goldNetWorth().catch(() => null),
          api.goldLedgerStats().catch(() => null),
          api.goldSniper().catch(() => null),
          api.goldHealth().catch(() => null),
        ]);
        this.goldScan = scan;
        this.goldHealth = health;
        if (flips && flips.items) {
          this.goldFlips = flips.items;
          this.goldCut = flips.auction_cut || 0.05;
          this.goldFlipsLive = !!flips.live;
        } else if (flips && flips.error) {
          this.goldError = flips.error;
        }
        this.goldMovers = (movers && movers.items) || [];
        if (movers && movers.from && movers.to) {
          this.goldMoverInfo = `${this.fmtAgo(movers.from)} → ${this.fmtAgo(movers.to)}`;
        } else if (movers && movers.reason) {
          this.goldMoverInfo = movers.reason;
        }
        this.goldNetWorth = worth || null;
        this.goldLedgerStats = lstats || null;
        this.goldAlerts = (alerts && alerts.items) || [];
        this.goldBuy = (buy && buy.items) || [];
        this.goldBuyTotal = (buy && buy.total) || 0;
        this.goldLedger = (ledger && ledger.items) || [];
        this.goldLedgerIncome = (ledger && ledger.income) || 0;
        this.goldLedgerExpense = (ledger && ledger.expense) || 0;
        this.goldLedgerNet = (ledger && ledger.net) || 0;
        this.goldSnipe = (snipe && snipe.items) || [];
        this.goldSnipeLive = !!(snipe && snipe.live);
      } catch (e) {
        // Never blank the whole page for one bad field — keep whatever loaded.
        console.error("loadGold failed:", e);
        if (!this.goldLoaded) this.goldError = "Could not load the gold data.";
      } finally {
        this.goldLoaded = true;
      }
    },
    // Sniper: ask the AI (free Baidu model) if a live under-target item is
    // worth buying. Cached server-side for an hour, so this is cheap.
    async goldAppraiseItem(itemId) {
      try {
        const a = await api.goldSniperAppraise(itemId);
        this.goldAppraise = { ...this.goldAppraise, [itemId]: a };
      } catch (e) {
        this.goldAppraise = {
          ...this.goldAppraise,
          [itemId]: { verdict: "pass", reason: "AI unavailable" },
        };
      }
    },
    // Alerts: name → item id via the listings cache (search box is by name).
    goldResolveItem(name) {
      const q = name.trim().toLowerCase();
      if (!q) return 0;
      const hit = (this.goldFlips || []).find((f) => f.name.toLowerCase() === q);
      if (hit) return hit.item_id;
      const wl = (this.ahWatch || []).find((w) => w.name.toLowerCase() === q);
      return wl ? wl.item_id : 0;
    },
    async goldAlertAdd() {
      const id = this.goldResolveItem(this.goldAlertItem);
      const target = parseFloat(this.goldAlertTarget);
      if (!id || !(target > 0)) return;
      await api.goldAlertAdd(id, target * 10000, "");
      this.goldAlertItem = "";
      this.goldAlertTarget = "";
      await this.loadGold(true);
    },
    async goldAlertRemove(id) {
      await api.goldAlertRemove(id);
      await this.loadGold(true);
    },
    async goldBuyAdd(itemId) {
      const id = itemId || this.goldResolveItem(this.goldBuyItem);
      const qty = parseInt(this.goldBuyQty, 10) || 1;
      if (!id) return;
      await api.goldBuyAdd(id, qty);
      this.goldBuyItem = "";
      this.goldBuyQty = "1";
      await this.loadGold(true);
    },
    async goldBuyToggle(b) {
      await api.goldBuyUpdate(b.id, { done: !b.done });
      await this.loadGold(true);
    },
    async goldBuyRemove(id) {
      await api.goldBuyRemove(id);
      await this.loadGold(true);
    },
    // How many of this item the guild bags already hold (merged bag scans).
    bagHave(itemId) {
      if (!this.guideBags) return 0;
      const b = this.guideBags[itemId];
      return b ? (b.n || 0) : 0;
    },
    // Craft Planner → Gold buy list: queue every reagent for one craft.
    async craftToBuy(r) {
      const have = this.bagHave;
      let added = 0;
      for (const rg of (r.reagents || [])) {
        const need = (rg.quantity || 1) - have(rg.id);
        if (need <= 0) continue;
        await api.goldBuyAdd(rg.id, need);
        added++;
      }
      this.goldTab = "buy";
      await this.loadGold(true);
      this.craftNotice = added
        ? `${added} reagent${added > 1 ? "s" : ""} queued on the buy list.`
        : "Guild bags already cover every reagent.";
    },
    // "I bought it" — log the line to the ledger and tick it off.
    async goldBuyLog(b) {
      const name = this.questName || (this.characters[0] && this.characters[0].name) || "";
      await api.goldLedgerAdd({
        name,
        kind: "buy",
        item_id: b.item_id,
        item_name: b.name,
        qty: b.qty,
        copper: b.cost || 0,
        note: "buy list",
      });
      await api.goldBuyUpdate(b.id, { done: true });
      await this.loadGold(true);
    },
    async goldLedgerAdd() {
      const copper = parseFloat(this.goldLedgerCopper);
      if (!(copper > 0)) return;
      const name = this.questName || (this.characters[0] && this.characters[0].name) || "";
      await api.goldLedgerAdd({
        name,
        kind: this.goldLedgerKind,
        item_name: this.goldLedgerItem.trim(),
        copper: copper * 10000,
      });
      this.goldLedgerItem = "";
      this.goldLedgerCopper = "";
      await this.loadGold(true);
    },
    // Copper → "1g 23s 45c" (gold hidden below 1g, like the game).
    fmtMoney(copper) {
      const c = Math.round(Number(copper) || 0);
      if (c < 100) return c + "c";
      const g = Math.floor(c / 10000);
      const s = Math.floor((c % 10000) / 100);
      const r = c % 100;
      if (!g) return `${s}s ${r}c`;
      return `${g}g ${s}s ${r}c`;
    },
    fmtNum(n) {
      const v = Number(n) || 0;
      return v.toLocaleString("en-GB");
    },
    // "2026-11-19T13:42:12Z" → "12 minutes ago".
    fmtAgo(iso) {
      const t = this.parseServerTime(iso);
      if (!t) return "";
      const mins = Math.max(0, Math.round((Date.now() - t) / 60000));
      if (mins < 1) return "just now";
      if (mins < 60) return `${mins} min ago`;
      const h = Math.floor(mins / 60);
      if (h < 24) return `${h}h ago`;
      return `${Math.floor(h / 24)}d ago`;
    },
    // --- Guides tab: live prices, bags, progress, crafters ----------------
    openGuides() {
      this.tab = "guides";
      this.loadRecipes(); // re-check in case the selected character changed
    },
    selectGuide(id) {
      this.guideSel = id;
      this.loadGuideData();
      this.loadRecipes();
    },
    // Prices for every item the visible guide references (one batched call).
    async loadGuideData() {
      const g = this.guides.find((x) => x.id === this.guideSel);
      if (!g) return;
      const ids = new Set();
      (g.shopping || []).forEach((s) =>
        (s.items || []).forEach((it) => it.id && ids.add(it.id))
      );
      (g.steps || []).forEach((st) =>
        (st.rows || []).forEach((row) =>
          (row.reagents || []).forEach((rg) => rg.id && ids.add(rg.id))
        )
      );
      (g.items || []).forEach((it) => it.id && ids.add(it.id));
      if (!ids.size) return;
      try {
        const res = await api.ahPrices([...ids].slice(0, 200));
        this.guidePrices = { ...(this.guidePrices || {}), ...(res.prices || {}) };
      } catch {
        /* prices are decoration — the guide works without them */
      }
    },
    // Merged bag scans from every character — "we already have 60 of these".
    async loadGuideBags() {
      try {
        const res = await api.ahBagsAll();
        const map = {};
        (res.items || []).forEach((b) => {
          map[b.item_id] = { n: b.count, chars: b.chars };
        });
        this.guideBags = map;
      } catch {
        this.guideBags = null;
      }
    },
    priceOf(id) {
      return (this.guidePrices && this.guidePrices[id]) || null;
    },
    haveOf(id) {
      return (this.guideBags && this.guideBags[id]) || null;
    },
    // "~52" / "12" / "408-459" → number (leading qty; ranges take the low end)
    qtyNum(q) {
      const m = String(q == null ? "" : q).match(/\d+/);
      return m ? parseInt(m[0], 10) : 0;
    },
    // Enough in our bags to cover this line?
    haveFull(it) {
      const need = this.qtyNum(it.qty);
      const h = it.id ? this.haveOf(it.id) : null;
      return !!(h && need > 0 && h.n >= need);
    },
    // Cost of one shopping-list tier at today's cheapest prices.
    tierTotal(s) {
      let sum = 0;
      let missing = 0;
      (s.items || []).forEach((it) => {
        const p = it.id ? this.priceOf(it.id) : null;
        if (p) sum += p.min * this.qtyNum(it.qty);
        else missing++;
      });
      return { sum, missing };
    },
    // −% badge when today's cheapest is 20%+ under the 7-day average.
    dealPct(id) {
      const p = this.priceOf(id);
      if (!p || !p.avg7 || !(p.min > 0) || p.min > 0.8 * p.avg7) return 0;
      return Math.round((1 - p.min / p.avg7) * 100);
    },
    // Tier checkboxes (progress tracker) — shopping ranges, else route ranges.
    guideTiers(g) {
      const src =
        (g.shopping && g.shopping.length && g.shopping) ||
        (g.steps && g.steps.length && g.steps) ||
        (g.gathering && g.gathering.length && g.gathering) ||
        [];
      return src.map((x) => x.range);
    },
    guidePct(g) {
      const tiers = this.guideTiers(g);
      if (!tiers.length) return 0;
      const done = (this.guideProgress[g.id] || []).filter((t) =>
        tiers.includes(t)
      ).length;
      return Math.round((done / tiers.length) * 100);
    },
    isTierDone(g, t) {
      return (this.guideProgress[g.id] || []).includes(t);
    },
    toggleTier(g, t) {
      const cur = new Set(this.guideProgress[g.id] || []);
      if (cur.has(t)) cur.delete(t);
      else cur.add(t);
      this.guideProgress = { ...this.guideProgress, [g.id]: [...cur] };
      try {
        localStorage.setItem(
          "munkehub_guide_progress",
          JSON.stringify(this.guideProgress)
        );
      } catch {
        /* private mode — progress just won't persist */
      }
    },
    // Guild members with this profession (addon-synced professions column).
    guideCrafters(g) {
      const want = (g.name || "").toLowerCase();
      return (this.characters || []).filter((c) =>
        (c.professions || "")
          .split(",")
          .some((p) => p.trim().toLowerCase() === want)
      );
    },
    // --- recipe list (Guides tab) -----------------------------------------
    // All recipes for a guide (static facts from recipes.js).
    recipeList(g) {
      const set = RECIPES[g.id];
      return (set && set.r) || [];
    },
    recipeKnownCount(g) {
      if (!this.learnedIds) return 0;
      return this.recipeList(g).filter((r) => this.learnedIds.has(r.id)).length;
    },
    // Filtered + searched rows for the recipe table.
    recipeRows(g) {
      let rows = this.recipeList(g).map((r) => ({
        ...r,
        known: this.learnedIds ? this.learnedIds.has(r.id) : false,
      }));
      if (this.recipeFilter === "known") rows = rows.filter((r) => r.known);
      else if (this.recipeFilter === "missing") rows = rows.filter((r) => !r.known);
      const q = this.recipeQuery.trim().toLowerCase();
      if (q) {
        rows = rows.filter((r) =>
          r.n.toLowerCase().includes(q) ||
          (r.src || []).some((s) => s.toLowerCase().includes(q)) ||
          (r.where || []).some((w) => w.toLowerCase().includes(q)) ||
          (r.rg || []).some(([id]) => this.itemName(id).toLowerCase().includes(q))
        );
      }
      return rows;
    },
    // item id -> name lookup for reagent search (built lazily from recipes.js)
    itemName(id) {
      if (!this._itemName) {
        this._itemName = {};
        Object.values(RECIPES).forEach((set) =>
          (set.r || []).forEach((r) => {
            if (r.mk && r.n && !this._itemName[r.mk]) this._itemName[r.mk] = r.n;
          })
        );
      }
      return this._itemName[id] || "";
    },
    // Load the selected character's learned recipe IDs (once per character).
    async loadRecipes() {
      const name = this.questName || (this.characters[0] && this.characters[0].name);
      if (!name) return;
      if (this._recipesFor === name && this.learnedIds) return;
      this.learnedLoading = true;
      try {
        const res = await api.recipes(name);
        this.learnedIds = new Set(res.ids || []);
        this._recipesFor = name;
      } catch {
        this.learnedIds = null;
      } finally {
        this.learnedLoading = false;
      }
    },
    classColor(c) {
      return CLASS_COLORS[(c.class || "").toLowerCase()] || "var(--ink)";
    },
    // --- presence ----------------------------------------------------------
    async loadPresence() {
      try {
        const res = await api.presence();
        this.presence = res.presence || {};
      } catch {
        this.presence = {};
      }
    },
    // --- Quest Helper ------------------------------------------------------
    async loadQuests() {
      // Follow the site-wide identity: the character I play is the default.
      if (!this.questName && !this.guestMode && this.activeCharacter) {
        this.questName = this.activeCharacter;
      }
      if (!this.questName && this.characters && this.characters.length) {
        this.questName = this.characters[0].name;
      }
      if (!this.questName) return;
      this.questError = "";
      this.quests = null;
      this.questAdvice = null;
      this.questAdviceError = "";
      try {
        this.quests = await api.quests(this.questName);
      } catch (e) {
        this.questError =
          String(e).includes("404")
            ? "No quest log synced yet for this character — /reload in game."
            : "Could not load the quest log.";
      }
      // leveling route for this level + race (facts, no AI)
      this.levelRoute = null;
      if (this.quests) {
        const ch = (this.characters || []).find((c) => c.name === this.questName);
        try {
          const r = await api.leveling(this.quests.level, ch ? ch.race : "");
          this.levelRoute = r.brackets || [];
        } catch {
          this.levelRoute = [];
        }
      }
      // NEW badges: ids not seen before this visit, then remember the set.
      // First visit has nothing to compare against — don't flag everything.
      const current = (this.quests.quests || []).map((x) => x.id);
      const seen = this.seenQuests[this.questName];
      this.newQuestIds = seen ? current.filter((id) => !seen.includes(id)) : [];
      this.seenQuests[this.questName] = current;
      saveSeenQuests(this.seenQuests);
      this.lfmPosted = 0;
      // who else is on these quests (group-up chips) + live LFM posts
      this.questOverlap = null;
      api.questOverlap(this.questName)
        .then((r) => { this.questOverlap = r.overlap || {}; })
        .catch(() => { this.questOverlap = {}; });
      this.loadBoard();
      // advice loads lazily with the log (cached 1h server-side)
      this.loadQuestAdvice(false);
    },
    // Guildies who have THIS quest in their own log (from /quests/overlap).
    questPartners(q) {
      if (!this.questOverlap) return [];
      return Object.entries(this.questOverlap)
        .filter(([, ids]) => ids.includes(q.id))
        .map(([n]) => n);
    },
    // The board's LFM post for a quest (posted from this tab), if any.
    lfmFor(q) {
      if (!this.board || !this.board.lfm) return null;
      const title = `LFM: ${q.title} (lvl ${q.level})`;
      return this.board.lfm.find((o) => o.item_name === title) || null;
    },
    lfmRoster(o) {
      return (o.claimed_by || "").split(",").map((s) => s.trim()).filter(Boolean);
    },
    // Join/leave an LFM from the quest card (same multi-claim semantics as
    // the Board tab — the API appends/removes just this name).
    async toggleLfm(q, o) {
      if (!this.postToken || !this.rsvpName) return;
      const joined = this.lfmRoster(o).includes(this.rsvpName);
      const ok = await api
        .boardOrderStatus(o.id, { name: this.rsvpName, status: joined ? "open" : "claimed" }, this.postToken)
        .then((res) => res && !res.error && res.ok)
        .catch(() => false);
      if (ok) {
        this.lfmJoinState = o.id;
        await this.loadBoard();
        setTimeout(() => { if (this.lfmJoinState === o.id) this.lfmJoinState = 0; }, 2500);
      }
    },
    async loadQuestAdvice(refresh) {
      if (!this.questName) return;
      this.questAdviceLoading = true;
      this.questAdviceError = "";
      try {
        this.questAdvice = await api.questAdvice(this.questName, refresh);
      } catch (e) {
        this.questAdvice = null;
        this.questAdviceError = String(e).includes("503")
          ? "AI advisor not configured (OPENROUTER_API_KEY missing)."
          : String(e).includes("502")
            ? "AI request failed — try again in a moment."
            : "No advice yet — accept some quests first.";
      } finally {
        this.questAdviceLoading = false;
      }
    },
    // --- Quest tab: NEW badges, dungeon LFM --------------------------------
    // Quest picked up since the last time this character's log was viewed.
    isNewQuest(q) {
      return this.newQuestIds.includes(q.id);
    },
    // Guildies within ±5 levels of a group quest (excluding the selected
    // character) — who could realistically run this dungeon with you.
    groupMates(q) {
      return (this.characters || [])
        .filter((c) => c.name !== this.questName && Math.abs((c.level || 0) - q.level) <= 5)
        .sort((a, b) => (b.level || 0) - (a.level || 0))
        .slice(0, 6);
    },
    // Needs a group: Dungeon/Raid tag or a suggested group size ≥ 2.
    isDungeonQuest(q) {
      if (q.complete || q.failed) return false;
      if (q.tag && /dungeon|raid/i.test(q.tag)) return true;
      return (q.group || 0) >= 2;
    },
    // Post "LFM: <quest>" as an open order on the Guild Board — claiming it
    // means "I'm in", done means it got finished.
    async postLfm(q) {
      if (!this.postToken || this.lfmPosted === q.id) return;
      // boardOrderAdd resolves with {error} on a rejected token instead of
      // throwing — check the body, don't trust the promise.
      const ok = await api
        .boardOrderAdd(
          {
            item_name: `LFM: ${q.title} (lvl ${q.level})`,
            qty: 1,
            wanted_by: this.questName,
            note: `Group quest — posted from the Quests tab. Claim = I'm in.`,
          },
          this.postToken
        )
        .then((res) => res && !res.error && res.ok)
        .catch(() => false);
      if (ok) {
        this.lfmPosted = q.id;
        setTimeout(() => { if (this.lfmPosted === q.id) this.lfmPosted = 0; }, 4000);
      } else {
        this.lfmFailed = q.id;
        setTimeout(() => { if (this.lfmFailed === q.id) this.lfmFailed = 0; }, 4000);
      }
    },
    // Difficulty color: green = at/above level, red = 5+ below (grey XP).
    questDiff(q) {
      const lvl = this.quests ? this.quests.level : 0;
      const d = q.level - lvl;
      if (d >= 0) return "qd-green";
      if (d >= -4) return "qd-yellow";
      if (d >= -7) return "qd-orange";
      return "qd-grey";
    },
    // How many of this objective's item are already in bags.
    bagHave(q, o) {
      if (o.type !== "item" || !o.id || !q.in_bag) return 0;
      return q.in_bag[String(o.id)] || 0;
    },
    objPct(o) {
      if (o.done) return 100;
      if (!o.need) return 0;
      return Math.min(100, Math.round((o.have / o.need) * 100));
    },
    isOnline(name) {
      return this.onlineSet.has(name);
    },
    // --- roster sort / filter ---------------------------------------------
    sortBy(key) {
      if (this.sortKey === key) {
        this.sortDir = -this.sortDir;
        return;
      }
      this.sortKey = key;
      const text = ["name", "race", "class", "profs"].includes(key);
      this.sortDir = text ? 1 : -1;
    },
    // "Cooking:175,Tailoring:127" → [{name, level}]
    profChips(c) {
      return (c.prof_levels || "")
        .split(",")
        .map((pair) => {
          const [name, lvl] = pair.split(":");
          return name && lvl ? { name: name.trim(), level: parseInt(lvl, 10) || 0 } : null;
        })
        .filter(Boolean);
    },
    // Not synced for over a week → warn in the Updated column.
    isStale(c) {
      const t = new Date(c.updated_at).getTime();
      return t > 0 && Date.now() - t > 7 * 24 * 3600 * 1000;
    },
    // This character's share of the guild bank (%).
    goldShare(c) {
      if (!this.stats || !this.stats.total_gold || !c.gold) return 0;
      return Math.round((c.gold / this.stats.total_gold) * 100);
    },
    // Plain-text roster for Discord / forum paste.
    copyRoster() {
      const lines = ["Munkeklubben roster — " + this.rosterRows.length + " characters"];
      this.rosterRows.forEach((c) => {
        const dot = this.isOnline(c.name) ? "🟢" : "⚪";
        const profs = this.profChips(c)
          .map((p) => p.name + " " + p.level)
          .join(", ");
        lines.push(
          `${dot} ${this.fullName(c)} — Lvl ${c.level} ${c.race} ${c.class}` +
            ` · iLvl ${Math.round(c.ilvl)}` +
            (c.gold > 0 ? " · " + this.fmtMoney(c.gold) : "") +
            (profs ? " · " + profs : "")
        );
      });
      const text = lines.join("\n");
      if (navigator.clipboard) navigator.clipboard.writeText(text).catch(() => {});
      this.copiedRoster = true;
      setTimeout(() => (this.copiedRoster = false), 1600);
    },
    // --- Roleplay ----------------------------------------------------------
    async loadRP() {
      try {
        this.rp = await api.rp();
        this.rpError = "";
      } catch {
        this.rpError = "Could not load the roleplay data.";
      }
      this.loadRPMe();
    },
    // "Who am I": my characters + my profiles. Also auto-picks my name for
    // posts/RSVPs so the site already knows which character I am.
    async loadRPMe() {
      if (!this.postToken) {
        this.rpMe = null;
        return;
      }
      try {
        const me = await api.rpMe(this.postToken);
        if (me && !me.error) {
          this.rpMe = me;
          // Restore the character I play.
          // Priority: an explicit guest choice on THIS browser wins (it is a
          // per-browser decision), then the server value (follows you across
          // browsers), then a local pick not yet pushed to the server.
          if (this.guestMode) {
            // Stay a guest — do not let the server value override it.
            this.activeCharacter = "";
          } else if (me.active_character) {
            this.activeCharacter = me.active_character;
            localStorage.setItem("munkehub_active_char", me.active_character);
          } else if (this.activeCharacter && me.characters &&
                     me.characters.some((c) => c.name === this.activeCharacter)) {
            // Picked on this browser before the server knew — push it up.
            this.setActiveCharacter();
          } else if (this.activeCharacter) {
            // Stale pick: the character is no longer synced under this token
            // (renamed, deleted, or a different member's token). Drop it so
            // the greeting, crest and dashboard do not point at a ghost.
            this.activeCharacter = "";
            localStorage.removeItem("munkehub_active_char");
          }
          if (!this.rsvpName && me.characters && me.characters.length) {
            this.rsvpName = me.characters[0].name;
            localStorage.setItem("munkehub_rsvp_name", this.rsvpName);
          }
          // Pre-select my character in the profile form (and journal picker
          // follows rsvpName) so nothing needs picking by hand.
          if (!this.rpProfile.character && me.characters && me.characters.length) {
            this.rpProfile.character = me.characters[0].name;
          }
          this.maybePromptIdentity();
          this.loadMeDash();
        } else {
          this.rpMe = null;
        }
      } catch {
        this.rpMe = null;
      }
    },
    // Load the personalised "your character" dashboard for the active
    // character. Silent no-op for guests / no token / no pick.
    async loadMeDash() {
      if (!this.postToken || this.guestMode || !this.activeCharacter) {
        this.meDash = null;
        this.meDashError = "";
        this.meDashFor = "";
        return;
      }
      const name = this.activeCharacter;
      this.meDashFor = name;
      try {
        const d = await api.meDashboard(name, this.postToken);
        if (this.meDashFor !== name) return; // identity changed mid-flight
        if (d && !d.error) {
          this.meDash = d;
          this.meDashError = "";
        } else {
          this.meDash = null;
          this.meDashError = (d && d.error) || "Could not load your character.";
        }
      } catch {
        if (this.meDashFor === name) {
          this.meDash = null;
          this.meDashError = "Could not load your character.";
        }
      }
    },
    // Show the "who are you?" modal on first visit — but only when there is
    // actually something to choose and no choice has been made yet.
    maybePromptIdentity() {
      if (!this.postToken) return; // no token = nothing to personalise
      if (this.activeCharacter || this.guestMode) return; // already decided
      if (!this.myCharacters.length) return; // nothing synced yet
      this.identityPrompt = true;
    },
    // Pick the character I play (from the modal or the header picker).
    async chooseIdentity(name) {
      if (!name) return;
      this.guestMode = false;
      localStorage.removeItem("munkehub_guest");
      this.activeCharacter = name;
      this.identityPrompt = false;
      await this.setActiveCharacter();
    },
    // "Just browsing" — no personalisation, no prompt, no server write.
    chooseGuest() {
      this.guestMode = true;
      this.activeCharacter = "";
      this.identityPrompt = false;
      localStorage.setItem("munkehub_guest", "1");
      localStorage.removeItem("munkehub_active_char");
    },
    // Save the character I play. This is the site-wide identity: quest helper,
    // bags, the AI coach and the roster highlight all follow it.
    async setActiveCharacter() {
      if (!this.postToken || !this.activeCharacter) return;
      this.activeSaving = true;
      localStorage.setItem("munkehub_active_char", this.activeCharacter);
      // Keep the other pickers in sync so the site feels like one identity.
      this.rsvpName = this.activeCharacter;
      localStorage.setItem("munkehub_rsvp_name", this.activeCharacter);
      this.questName = this.activeCharacter;
      this.ahBagsName = this.activeCharacter;
      this.coachCharacter = this.activeCharacter;
      try {
        const r = await api.rpSetActive(this.activeCharacter, this.postToken);
        if (r && r.error) {
          this.rpError = r.error;
        }
      } catch {
        // Offline: the localStorage copy still applies on this browser.
      } finally {
        this.activeSaving = false;
      }
      this.loadMeDash();
    },
    // Edit/delete buttons only on my own (or unclaimed) profiles.
    canEditProfile(p) {
      if (!this.rpMe) return false;
      return p.token_id === 0 || p.token_id === this.rpMe.token_id;
    },
    // Journals / scenes / lore: only the author (or an unclaimed entry) can
    // be removed. Lore stays wiki-editable by anyone — only delete is locked.
    canEditEntry(e) {
      if (!this.rpMe) return false;
      return !e.token_id || e.token_id === this.rpMe.token_id;
    },
    // --- AI RP coach -------------------------------------------------------
    // Load my own recent in-game chat lines (private, 30-min window) so the
    // coach panel can show exactly what the AI will see.
    async loadChatlog() {
      if (!this.postToken) {
        this.chatlogLines = [];
        return;
      }
      if (!this.coachCharacter) {
        const mine = (!this.guestMode && this.activeCharacter)
          ? this.profileChars.find((c) => c.name === this.activeCharacter)
          : this.profileChars[0];
        this.coachCharacter = mine ? mine.name : "";
      }
      if (!this.coachCharacter) return;
      try {
        const r = await api.rpChatlog(this.coachCharacter, this.postToken);
        this.chatlogLines = (r && r.lines) || [];
      } catch {
        this.chatlogLines = [];
      }
    },
    // Ask the coach what to say next. Sends my character + question; the API
    // adds my profile and recent chat as context.
    async askCoach() {
      const q = this.coachQuestion.trim();
      if (!q || this.coachLoading) return;
      if (!this.postToken) {
        this.coachError = "The coach needs your member token — set it once on the Announcements tab.";
        return;
      }
      this.coachLoading = true;
      this.coachError = "";
      this.coachResult = null;
      try {
        const r = await api.rpCoach(
          { character: this.coachCharacter, question: q },
          this.postToken
        );
        if (r && !r.error && (r.reply || (r.suggestions && r.suggestions.length))) {
          this.coachResult = r;
        } else {
          this.coachError = (r && r.error) || "The coach could not answer — try again.";
        }
      } catch {
        this.coachError = "The coach could not answer — check your connection and token.";
      } finally {
        this.coachLoading = false;
      }
    },
    copyText(text) {
      if (navigator.clipboard) navigator.clipboard.writeText(text).catch(() => {});
    },
    // --- MunkeAI chat (floating window) ---------------------------------
    toggleAI() {
      this.aiOpen = !this.aiOpen;
      if (this.aiOpen) {
        this.aiUnread = 0;
        this.loadAIStatus();
        this.scrollAI();
      }
    },
    async loadAIStatus() {
      if (this.aiStatus) return;
      try {
        this.aiStatus = await api.aiStatus();
      } catch {
        this.aiStatus = { configured: false };
      }
    },
    resetAI() {
      this.aiMessages = [];
      this.aiError = "";
      this.aiInput = "";
      this.aiUnread = 0;
      this.closeAISuggest();
    },
    // --- autocomplete for item / quest names ----------------------------
    // The word under the cursor is what we look up. Typing "Benedi" suggests
    // "Benediction"; picking it replaces just that word, leaving the rest of
    // the sentence intact.
    aiCurrentWord() {
      const el = this.$refs.aiInput;
      const text = this.aiInput || "";
      const caret = el && typeof el.selectionStart === "number"
        ? el.selectionStart : text.length;
      const before = text.slice(0, caret);
      const m = before.match(/[A-Za-z0-9'’\-]+$/);
      if (!m) return { word: "", start: caret, end: caret };
      const word = m[0];
      const start = caret - word.length;
      // extend to the end of the word (caret may be mid-word)
      const after = text.slice(caret).match(/^[A-Za-z0-9'’\-]*/);
      const end = caret + (after ? after[0].length : 0);
      return { word, start, end };
    },
    onAIInput() {
      if (this.aiSuggestTimer) clearTimeout(this.aiSuggestTimer);
      const { word } = this.aiCurrentWord();
      if (word.length < 2) {
        this.closeAISuggest();
        return;
      }
      // Already showing suggestions for this exact word — keep them.
      if (word === this.aiSuggestFor && this.aiSuggest.length) return;
      this.aiSuggestTimer = setTimeout(() => this.fetchAISuggest(word), 180);
    },
    async fetchAISuggest(word) {
      try {
        const r = await api.aiAutocomplete(word);
        // Ignore a stale response if the user kept typing.
        if (this.aiCurrentWord().word !== word) return;
        this.aiSuggest = (r && r.suggestions) || [];
        this.aiSuggestIdx = -1;
        this.aiSuggestFor = word;
      } catch {
        this.aiSuggest = [];
      }
    },
    closeAISuggest() {
      if (this.aiSuggestTimer) clearTimeout(this.aiSuggestTimer);
      this.aiSuggest = [];
      this.aiSuggestIdx = -1;
      this.aiSuggestFor = "";
    },
    onAIKeydown(e) {
      if (!this.aiSuggest.length) return;
      if (e.key === "ArrowDown") {
        e.preventDefault();
        this.aiSuggestIdx = (this.aiSuggestIdx + 1) % this.aiSuggest.length;
      } else if (e.key === "ArrowUp") {
        e.preventDefault();
        this.aiSuggestIdx =
          this.aiSuggestIdx <= 0 ? this.aiSuggest.length - 1 : this.aiSuggestIdx - 1;
      } else if (e.key === "Tab" || (e.key === "Enter" && this.aiSuggestIdx >= 0)) {
        e.preventDefault();
        this.pickAISuggest(this.aiSuggest[this.aiSuggestIdx >= 0 ? this.aiSuggestIdx : 0]);
      } else if (e.key === "Escape") {
        this.closeAISuggest();
      }
    },
    pickAISuggest(s) {
      if (!s) return;
      const { start, end } = this.aiCurrentWord();
      const text = this.aiInput || "";
      this.aiInput = text.slice(0, start) + s.name + text.slice(end);
      this.closeAISuggest();
      // Put the caret right after the inserted name.
      this.$nextTick(() => {
        const el = this.$refs.aiInput;
        if (el) {
          const pos = start + s.name.length;
          el.focus();
          el.setSelectionRange(pos, pos);
        }
      });
    },
    askAI(text) {
      this.aiInput = text;
      this.sendAI();
    },
    async sendAI() {
      const q = this.aiInput.trim();
      if (!q || this.aiLoading) return;
      this.aiError = "";
      this.aiMessages.push({ role: "user", content: q });
      this.aiInput = "";
      this.aiLoading = true;
      this.scrollAI();
      try {
        const r = await api.aiChat(
          this.aiMessages,
          this.postToken,
          this.aiTailored && !this.guestMode ? this.activeCharacter : "",
          this.aiTailored && !this.guestMode
        );
        this.aiMessages.push({ role: "assistant", content: r.reply });
        // If the window was closed while waiting, flag the reply.
        if (!this.aiOpen) this.aiUnread++;
      } catch (e) {
        this.aiError = (e && e.message) || "MunkeAI could not answer — try again.";
        // Drop the unanswered question so a retry does not duplicate it.
        this.aiMessages.pop();
        this.aiInput = q;
      } finally {
        this.aiLoading = false;
        this.scrollAI();
      }
    },
    scrollAI() {
      this.$nextTick(() => {
        const el = this.$refs.aiThread;
        if (el) el.scrollTop = el.scrollHeight;
      });
    },
    // Minimal, safe markdown for AI replies: escape HTML first, then allow
    // **bold**, *italic*, `code`, bullet lines and line breaks. No links, no
    // raw HTML — the model's text can never inject markup.
    aiHtml(text) {
      const esc = (s) =>
        s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");
      const lines = esc(String(text || "")).split("\n");
      const out = [];
      let inList = false;
      const inline = (s) =>
        s
          .replace(/\*\*([^*]+)\*\*/g, "<b>$1</b>")
          .replace(/(^|[^*])\*([^*\n]+)\*/g, "$1<i>$2</i>")
          .replace(/`([^`]+)`/g, "<code>$1</code>");
      for (const raw of lines) {
        const line = raw.trimEnd();
        const bullet = line.match(/^\s*[-*•]\s+(.*)$/);
        if (bullet) {
          if (!inList) {
            out.push("<ul>");
            inList = true;
          }
          out.push("<li>" + inline(bullet[1]) + "</li>");
          continue;
        }
        if (inList) {
          out.push("</ul>");
          inList = false;
        }
        if (line.trim() === "") {
          out.push("<br>");
        } else {
          out.push("<p>" + inline(line) + "</p>");
        }
      }
      if (inList) out.push("</ul>");
      return out.join("");
    },
    // AI writes a COMPLETE profile from the character's game data — shown as
    // a preview the member can read, tweak and accept (they are new to RP).
    async draftProfile() {
      if (!this.rpProfile.character || this.rpDrafting) return;
      if (!this.postToken) {
        this.rpSuggestErr = "AI drafts need your member token — set it once on the Announcements tab.";
        return;
      }
      this.rpDrafting = true;
      this.rpSuggestErr = "";
      this.rpDraft = null;
      try {
        const r = await api.rpProfileDraft(this.rpProfile.character, this.postToken);
        if (r && r.draft) {
          this.rpDraft = { ...r.draft, character: this.rpProfile.character };
        } else {
          this.rpSuggestErr = (r && r.error) || "AI draft failed — try again.";
        }
      } catch {
        this.rpSuggestErr = "AI draft failed — check your connection and token.";
      } finally {
        this.rpDrafting = false;
      }
    },
    // Accept the preview: fill the form fields (still editable before saving).
    useDraft() {
      if (!this.rpDraft) return;
      this.rpProfile = {
        character: this.rpDraft.character || this.rpProfile.character,
        summary: this.rpDraft.summary || "",
        backstory: this.rpDraft.backstory || "",
        appearance: this.rpDraft.appearance || "",
        personality: this.rpDraft.personality || "",
        rp_rules: this.rpDraft.rp_rules || "",
      };
      this.rpDraft = null;
    },
    resetProfile() {
      // Keep my character pre-selected — only the text fields clear.
      const mine = (this.rpMe && this.rpMe.characters && this.rpMe.characters[0])
        ? this.rpMe.characters[0].name : "";
      this.rpProfile = { character: mine, summary: "", backstory: "", appearance: "", personality: "", rp_rules: "" };
      this.rpDraft = null;
    },
    editProfile(p) {
      this.rpDraft = null; // a preview for another character must not linger
      this.rpProfile = {
        character: p.character,
        summary: p.summary || "",
        backstory: p.backstory || "",
        appearance: p.appearance || "",
        personality: p.personality || "",
        rp_rules: p.rp_rules || "",
      };
      window.scrollTo({ top: 0, behavior: "smooth" });
    },
    async saveProfile() {
      if (!this.rpProfile.character) return;
      const ok = await api
        .rpProfileSave({ ...this.rpProfile, author: this.rsvpName || "" }, this.postToken)
        .then((r) => r && !r.error && r.ok)
        .catch(() => false);
      if (ok) {
        this.resetProfile();
        await this.loadRP();
      } else {
        this.rpError = "Saving failed — check your member token.";
      }
    },
    async addJournal() {
      if (!this.rpJournal.title.trim() || !this.rpJournal.body.trim()) return;
      const ok = await api
        .rpJournalAdd({ ...this.rpJournal, author: this.rsvpName || "" }, this.postToken)
        .then((r) => r && !r.error && r.ok)
        .catch(() => false);
      if (ok) {
        this.rpJournal = { character: "", title: "", body: "" };
        await this.loadRP();
      } else {
        this.rpError = "Posting failed — check your member token.";
      }
    },
    async addScene() {
      if (!this.rpScene.title.trim() || !this.rpScene.body.trim()) return;
      const ok = await api
        .rpSceneAdd({ ...this.rpScene, author: this.rsvpName || "" }, this.postToken)
        .then((r) => r && !r.error && r.ok)
        .catch(() => false);
      if (ok) {
        this.rpScene = { title: "", participants: "", when_text: "", location: "", body: "" };
        await this.loadRP();
      } else {
        this.rpError = "Logging failed — check your member token.";
      }
    },
    editLore(l) {
      this.rpLore = { title: l.title, category: l.category || "General", body: l.body || "" };
      this.rpLoreEditing = true;
      window.scrollTo({ top: 0, behavior: "smooth" });
    },
    resetLore() {
      this.rpLore = { title: "", category: "Places", body: "" };
      this.rpLoreEditing = false;
    },
    async saveLore() {
      if (!this.rpLore.title.trim() || !this.rpLore.body.trim()) return;
      const ok = await api
        .rpLoreSave({ ...this.rpLore, author: this.rsvpName || "" }, this.postToken)
        .then((r) => r && !r.error && r.ok)
        .catch(() => false);
      if (ok) {
        this.resetLore();
        await this.loadRP();
      } else {
        this.rpError = "Saving failed — check your member token.";
      }
    },
    async removeRP(kind, id) {
      try {
        const r = await api.rpDelete(kind, id, this.postToken);
        if (!r || r.error || !r.ok) {
          this.rpError = (r && r.error) || "Remove failed — check your member token.";
          return;
        }
        if (kind === "profiles" && this.rpProfile.character === id) this.resetProfile();
        if (kind === "lore" && this.rpLoreEditing && this.rpLore.title === id) this.resetLore();
        await this.loadRP();
      } catch {
        this.rpError = "Remove failed — check your member token.";
      }
    },
    // --- AI field suggestions (DeepSeek V4 Flash) --------------------------
    // One uncached call per press. The suggestion REPLACES the field's
    // current text — the writer can edit or discard it before posting.
    async suggestRP(field, form, key) {
      if (!this.postToken) {
        this.rpSuggestErr = "AI suggestions need your member token — set it once on the Announcements tab.";
        return;
      }
      if (this.rpSuggesting[field]) return;
      this.rpSuggesting[field] = true;
      this.rpSuggestErr = "";
      try {
        const r = await api.rpSuggest(
          { field, context: this.rpContextFor(form), text: this[form][key] || "" },
          this.postToken
        );
        if (r && r.suggestion) {
          this[form][key] = r.suggestion;
        } else {
          this.rpSuggestErr = (r && r.error) || "AI suggestion failed — try again.";
        }
      } catch {
        this.rpSuggestErr = "AI suggestion failed — check your connection and token.";
      } finally {
        this.rpSuggesting[field] = false;
      }
    },
    // What the model should know about the entry it is writing into.
    rpContextFor(form) {
      const lines = [];
      if (form === "rpProfile") {
        if (this.rpProfile.character) lines.push(`Character: ${this.rpProfile.character}`);
        if (this.rpProfile.summary) lines.push(`Summary so far: ${this.rpProfile.summary}`);
      } else if (form === "rpJournal") {
        if (this.rpJournal.character) lines.push(`Writing as: ${this.rpJournal.character}`);
        if (this.rpJournal.title) lines.push(`Title: ${this.rpJournal.title}`);
      } else if (form === "rpScene") {
        if (this.rpScene.title) lines.push(`Scene title: ${this.rpScene.title}`);
        if (this.rpScene.participants) lines.push(`Participants: ${this.rpScene.participants}`);
        if (this.rpScene.location) lines.push(`Where: ${this.rpScene.location}`);
        if (this.rpScene.when_text) lines.push(`When: ${this.rpScene.when_text}`);
      } else if (form === "rpLore") {
        if (this.rpLore.title) lines.push(`Entry title: ${this.rpLore.title}`);
        if (this.rpLore.category) lines.push(`Category: ${this.rpLore.category}`);
      }
      return lines.join("\n");
    },
    // --- Guild Board -------------------------------------------------------
    async loadBoard() {
      try {
        this.board = await api.board();
        this.boardError = "";
      } catch {
        this.boardError = "Could not load the board.";
      }
    },
    async addOrder() {
      if (!this.newOrder.item_name.trim()) return;
      try {
        await api.boardOrderAdd(
          { ...this.newOrder, qty: parseInt(this.newOrder.qty, 10) || 1 },
          this.postToken
        );
        this.newOrder = { item_name: "", qty: 1, wanted_by: "", note: "" };
        await this.loadBoard();
      } catch {
        this.boardError = "Posting failed — check your member token.";
      }
    },
    async setOrderStatus(o, status) {
      try {
        await api.boardOrderStatus(o.id, { name: this.rsvpName || "Someone", status }, this.postToken);
        await this.loadBoard();
      } catch {
        this.boardError = "Update failed — check your member token.";
      }
    },
    async removeOrder(o) {
      try {
        await api.boardOrderDelete(o.id, this.postToken);
        await this.loadBoard();
      } catch {
        /* friends-only site — ignore */
      }
    },
    async addEvent() {
      if (!this.newEvent.title.trim()) return;
      try {
        await api.boardEventAdd(this.newEvent, this.postToken);
        this.newEvent = { title: "", when_text: "", note: "" };
        await this.loadBoard();
      } catch {
        this.boardError = "Posting failed — check your member token.";
      }
    },
    async removeEvent(e) {
      try {
        await api.boardEventDelete(e.id, this.postToken);
        await this.loadBoard();
      } catch {
        /* ignore */
      }
    },
    async rsvp(e, status) {
      if (!this.rsvpName.trim()) {
        this.boardError = "Pick your name first (top of the board).";
        return;
      }
      localStorage.setItem("munkehub_rsvp_name", this.rsvpName.trim());
      try {
        await api.boardRsvp(e.id, { name: this.rsvpName.trim(), status }, this.postToken);
        await this.loadBoard();
      } catch {
        this.boardError = "RSVP failed — check your member token.";
      }
    },
    rsvpCount(e, status) {
      return (e.rsvps || []).filter((r) => r.status === status).length;
    },
    myRsvp(e) {
      const me = (e.rsvps || []).find((r) => r.name === this.rsvpName.trim());
      return me ? me.status : "";
    },
    // --- raid roles (tank / heal / dps sign-ups) --------------------------
    myRole(e) {
      const me = (e.rsvps || []).find((r) => r.name === this.rsvpName.trim());
      return me && me.role ? me.role : "";
    },
    roleCount(e, key) {
      return (e.rsvps || []).filter((r) => r.role === key && r.status !== "no").length;
    },
    // Toggle my role: clicking the active one clears it. Keeps my current
    // attendance status (going/maybe) — only the role changes.
    async setRole(e, key) {
      if (!this.rsvpName.trim()) {
        this.boardError = "Pick your name first (top of the board).";
        return;
      }
      localStorage.setItem("munkehub_rsvp_name", this.rsvpName.trim());
      const status = this.myRsvp(e) || "yes";
      const role = this.myRole(e) === key ? "" : key;
      try {
        await api.boardRsvp(e.id, { name: this.rsvpName.trim(), status, role }, this.postToken);
        await this.loadBoard();
      } catch {
        this.boardError = "Role sign-up failed — check your member token.";
      }
    },
    // "2 going: 1 tank, 1 heal — 0 DPS open" style summary for raid nights.
    roleBreak(e) {
      const going = (e.rsvps || []).filter((r) => r.status === "yes");
      if (!going.length) return "";
      const parts = this.raidRoles
        .map((r) => {
          const n = going.filter((x) => x.role === r.key).length;
          return n ? `${n} ${r.name.toLowerCase()}` : "";
        })
        .filter(Boolean);
      const noRole = going.filter((x) => !x.role).length;
      if (noRole) parts.push(`${noRole} no role`);
      return `Going: ${parts.join(', ')}`;
    },
    // --- item detail popup -------------------------------------------------
    async openItem(id, name) {
      this.itemPopup = { id, name, price: null, points: [] };
      try {
        const [pr, hi] = await Promise.all([api.ahPrices([id]), api.ahHistory([id])]);
        this.itemPopup = {
          id,
          name,
          price: (pr.prices && pr.prices[id]) || null,
          points: (hi.points && hi.points[id]) || [],
        };
      } catch {
        /* keep the popup open with what we have */
      }
    },
    closeItem() {
      this.itemPopup = null;
    },
    // --- buy list cart -----------------------------------------------------
    cartText() {
      const c = this.buyCart;
      if (!c) return "";
      const lines = c.rows
        .filter((r) => r.need > 0)
        .map((r) => `${r.need}x ${r.name}`);
      return lines.join("\n") + `\nTotal: ${this.fmtMoney(c.total)}`;
    },
    async copyCart() {
      try {
        await navigator.clipboard.writeText(this.cartText());
      } catch {
        /* clipboard blocked — the text is visible for manual copy */
      }
    },
    classSlug(cls) {
      return "c-" + (cls || "").toLowerCase().replace(/[^a-z]/g, "");
    },
    fullName(c) {
      return c.last_name ? c.name + " " + c.last_name : c.name;
    },
    // 3D character render from Blizzard's render service. Bucket = id % 256.
    renderSrc(c) {
      if (!c.bid || this.renderFailed[c.id]) return "";
      const bucket = c.bid % 256;
      return (
        "https://render.worldofwarcraft.com/forever-eu/character/" +
        bucket + "/" + c.bid + "-main-raw.png"
      );
    },
    markRenderFail(c) {
      this.renderFailed = { ...this.renderFailed, [c.id]: true };
    },
    // Armory gearscore: sum of round(ilvl * quality weight).
    // Weights verified against armorywowforever.com (302 for Brix).
    gearscore(c) {
      const w = { 1: 0.5, 2: 0.6, 3: 0.7, 4: 0.8 };
      return this.parseGear(c).reduce(
        (sum, g) => sum + Math.round((g.ilvl || 0) * (w[g.q] || 0)),
        0
      );
    },
    // Avatar: spec icon when available, else the class icon (fileIDs served
    // by foreverdb.net through our icon endpoint), else the SVG glyph below.
    avatarSrc(c) {
      if (c.spec_icon) return "/api/v1/icon/" + c.spec_icon;
      const fid = CLASS_ICON_FID[(c.class || "").toLowerCase()];
      return fid ? "/api/v1/icon/" + fid : "";
    },
    // Original simple SVG glyphs per class (drawn for MunkeHub — no game assets)
    classGlyph(cls) {
      const g = {
        warrior: '<path d="M12 3l2 6 6 2-6 2-2 6-2-6-6-2 6-2z"/>', // blade star
        paladin: '<path d="M12 3l7 3v6c0 4-3 7-7 9-4-2-7-5-7-9V6z"/>', // shield
        hunter: '<path d="M4 20L18 6M18 6l-1 6M18 6l-6 1M18 6l1 6M18 6l-1-6" stroke-width="2" fill="none" stroke="currentColor"/>', // arrow
        rogue: '<path d="M12 3l3 9-3 9-3-9z M7 12h10" stroke-width="1.5" fill="currentColor"/>', // dagger
        priest: '<path d="M10 4h4v6h6v4h-6v6h-4v-6H4v-4h6z"/>', // cross
        deathknight: '<path d="M12 3v18M4.2 7.5l15.6 9M19.8 7.5l-15.6 9" stroke-width="2" stroke="currentColor" fill="none"/>', // rune star
        shaman: '<path d="M8 4h8v4H8zM7 10h10v4H7zM8 16h8v4H8z"/>', // totem
        mage: '<path d="M12 2l2.5 7.5L22 12l-7.5 2.5L12 22l-2.5-7.5L2 12l7.5-2.5z"/>', // arcane star
        warlock: '<path d="M12 3c4 5 6 7 6 11a6 6 0 11-12 0c0-4 2-6 6-11z"/>', // flame
        monk: '<circle cx="12" cy="12" r="7" fill="none" stroke="currentColor" stroke-width="3" stroke-dasharray="30 14"/>', // enso
        druid: '<path d="M12 3c5 3 7 7 6 12-4 1-8-1-9-5-1-3 1-6 3-7zM11 12c-1 3-3 5-6 6 1-5 3-7 6-6z"/>', // leaf
        demonhunter: '<path d="M4 6c3 0 5 2 6 6-2-1-4-1-6 1zM20 6c-3 0-5 2-6 6 2-1 4-1 6 1z"/>', // horns
        evoker: '<path d="M12 3l8 9-8 9-8-9z"/>', // scale
      };
      const slug = (cls || "").toLowerCase().replace(/[^a-z]/g, "");
      const body = g[slug] || g.warrior;
      return '<svg viewBox="0 0 24 24" width="22" height="22" fill="currentColor">' + body + '</svg>';
    },
    toggleRow(id) {
      if (this.openRow === id) {
        this.closeViewer(id);
        this.openRow = null;
        return;
      }
      if (this.openRow !== null) this.closeViewer(this.openRow);
      this.openRow = id;
      const c = (this.characters || []).find((x) => x.id === id);
      if (c) this.openViewer(c);
    },
    // --- 3D model viewer (wowhead ZamModelViewer — drag to rotate) ---------
    viewerActive(c) {
      const s = this.viewerState[c.id];
      return s === "loading" || s === "ready";
    },
    wowheadUrl(g) {
      return "https://www.wowhead.com/forever/item=" + g.id;
    },
    wowheadItem(id) {
      return "https://www.wowhead.com/forever/item=" + id;
    },
    wowheadSpell(id) {
      return "https://www.wowhead.com/forever/spell=" + id;
    },
    // craft links: spells (recipes) vs items depending on link kind
    wowheadLink(c) {
      return "https://www.wowhead.com/forever/" + (c.k === "item" ? "item=" : "spell=") + c.id;
    },
    // --- talents tab -------------------------------------------------------
    setSheetTab(c, t) {
      const cur = this.sheetTab[c.id] || "char";
      if (cur === t) return;
      this.sheetTab = { ...this.sheetTab, [c.id]: t };
      if (t === "talents") {
        this.closeViewer(c.id); // hidden canvas must not keep rendering
        this.loadTalents(c);
      } else {
        this.openViewer(c); // re-init: v-if destroyed the container
      }
    },
    talentState(c) {
      const d = this.talentData[c.id];
      if (!d || d.loading) return "loading";
      if (d.error) return "error";
      if (d.empty || !d.layout || !d.talents || !Array.isArray(d.talents.trees)) {
        return "empty";
      }
      return "ok";
    },
    async loadTalents(c) {
      if (this.talentData[c.id]) return;
      this.talentData = { ...this.talentData, [c.id]: { loading: true } };
      try {
        const slug = c.last_name ? c.name + "-" + c.last_name : c.name;
        const sheet = await api.charModel(slug); // {model, talents, classId}
        // talents = array of builds [{active, trees}] — use the active one
        const builds = Array.isArray(sheet.talents) ? sheet.talents : sheet.talents ? [sheet.talents] : [];
        const build = builds.find((b) => b && b.active) || builds[0];
        if (!build || !Array.isArray(build.trees) || !sheet.classId) {
          this.talentData = { ...this.talentData, [c.id]: { empty: true } };
          return;
        }
        const layout = await api.talentLayout(sheet.classId);
        this.talentData = { ...this.talentData, [c.id]: { layout, talents: build } };
      } catch (err) {
        console.warn("MunkeHub talents:", err);
        this.talentData = { ...this.talentData, [c.id]: { error: true } };
      }
    },
    talentLayout(c) {
      const d = this.talentData[c.id];
      return d && d.layout ? d.layout : null;
    },
    charTalentTree(c, layoutTree) {
      const d = this.talentData[c.id];
      if (!d || !d.talents) return null;
      return (d.talents.trees || []).find((x) => x.id === layoutTree.id) || null;
    },
    treePoints(c, t) {
      const tree = this.charTalentTree(c, t);
      return tree ? tree.points : 0;
    },
    talentRank(c, t, n) {
      const tree = this.charTalentTree(c, t);
      if (!tree) return 0;
      const tal = (tree.talents || []).find((x) => x.id === n.id);
      return tal ? tal.rank : 0;
    },
    talentClass(c, t, n) {
      const r = this.talentRank(c, t, n);
      const max = n.ranks && n.ranks.length ? n.ranks.length : 1;
      if (r <= 0) return "off";
      return r >= max ? "max" : "part";
    },
    talentPos(n) {
      return { left: n.col * 60 + "px", top: n.row * 60 + "px" };
    },
    talentUrl(n) {
      const spell = n.ranks && n.ranks.length ? n.ranks[0] : 0;
      return "https://www.wowhead.com/forever/spell=" + spell;
    },
    // Layout gives a Blizzard icon URL; route through our icon cache by
    // texture name (zamimg, cached forever) instead of hotlinking.
    talentIcon(n) {
      if (!n.icon) return "";
      const base = n.icon.split("/").pop().split("?")[0];
      const name = base.replace(/\.(jpg|png|webp|gif)$/i, "");
      return /^[a-z0-9_]+$/i.test(name) ? "/api/v1/icon/" + name : n.icon;
    },
    // Grid box sized to the tree's actual rows/cols (armory uses a fixed
    // 4×7 grid; computing keeps odd trees centered).
    gridStyle(tree) {
      let mc = 0, mr = 0;
      tree.talents.forEach((n) => {
        if (n.col > mc) mc = n.col;
        if (n.row > mr) mr = n.row;
      });
      return { width: (mc + 1) * 60 + "px", height: (mr + 1) * 60 + "px" };
    },
    // Connector lines from prereq → talent (same column/row only). The line
    // spans the full gap, so consecutive edges merge into one long line —
    // exactly how the armory renders them.
    connectorLinks(tree) {
      const byId = {};
      tree.talents.forEach((n) => (byId[n.id] = n));
      const out = [];
      tree.talents.forEach((n) => {
        const p = n.prereq && byId[n.prereq.id];
        if (!p) return;
        if (p.col === n.col && n.row > p.row) {
          out.push(
            `left:${p.col * 60 + 29}px;top:${p.row * 60 + 30}px;` +
            `width:3px;height:${(n.row - p.row) * 60}px`
          );
        } else if (p.row === n.row && n.col > p.col) {
          out.push(
            `left:${p.col * 60 + 30}px;top:${p.row * 60 + 29}px;` +
            `width:${(n.col - p.col) * 60}px;height:3px`
          );
        }
      });
      return out;
    },
    // Icon chain: fileID (foreverdb) first — if that 404s (some items are
    // missing there), retry with the itemID (wowhead resolves the name).
    // Second failure = hide the img, keep the quality border.
    iconFallback(ev, g) {
      const img = ev.target;
      if (g.id && !img.dataset.triedId) {
        img.dataset.triedId = "1";
        img.src = "/api/v1/icon/" + g.id;
        return;
      }
      img.style.display = "none";
    },
    webglAvailable() {
      try {
        const cv = document.createElement("canvas");
        return !!(
          window.WebGLRenderingContext &&
          (cv.getContext("webgl") || cv.getContext("experimental-webgl"))
        );
      } catch (e) {
        return false;
      }
    },
    loadViewerScript() {
      if (!VIEWER_SCRIPT) {
        VIEWER_SCRIPT = new Promise((resolve, reject) => {
          const s = document.createElement("script");
          // wowhead's viewer, served through our asset proxy (their CDN
          // sends no CORS headers — but a <script> tag wouldn't care; the
          // proxy also covers every asset the viewer fetches via XHR).
          s.src = "/api/v1/mv/deployment/viewer/35ee72d/viewer.min.js";
          s.onload = () => resolve();
          s.onerror = () => {
            VIEWER_SCRIPT = null;
            reject(new Error("viewer script failed"));
          };
          document.head.appendChild(s);
        });
      }
      return VIEWER_SCRIPT;
    },
    async openViewer(c) {
      if (this.viewerState[c.id]) return;
      this.viewerState = { ...this.viewerState, [c.id]: "loading" };
      if (!this.webglAvailable()) {
        this.viewerState = { ...this.viewerState, [c.id]: "static" };
        return;
      }
      try {
        // The viewer expects Wowhead globals (tooltips.js defines WH but
        // not all of these) — same shim the armory uses.
        window.WH = window.WH || {};
        window.WH.debug = window.WH.debug || function () {};
        window.WH.defaultAnimation = window.WH.defaultAnimation || "Stand";
        window.WH.WebP = window.WH.WebP || {
          getImageExtension: function () { return ".webp"; },
        };
        await this.loadViewerScript();
        const slug = c.last_name ? c.name + "-" + c.last_name : c.name;
        const sheet = await api.charModel(slug); // {model, talents, classId}
        const model = sheet.model || {};
        if (this.openRow !== c.id || VIEWERS[c.id]) return;
        await this.$nextTick();
        const el = document.getElementById("mv-" + c.id);
        if (!el || this.openRow !== c.id || VIEWERS[c.id]) return;
        el.innerHTML = "";
        const viewer = new window.ZamModelViewer({
          type: 2, // Wowhead
          contentPath: "/api/v1/mv/",
          container: window.jQuery(el),
          // guard against a zero-size container (viewer throws on aspect 0)
          aspect: (el.clientWidth || 360) / (el.clientHeight || 400),
          hd: false,
          items: model.items || [],
          models: { id: model.modelId, type: 16 },
          charCustomization: { options: model.customizations || [] },
          background: "stage.png", // resolved as contentPath + background
          bgScale: [1, 1],
        });
        VIEWERS[c.id] = viewer;
        this.viewerState = { ...this.viewerState, [c.id]: "ready" };
      } catch (err) {
        console.warn("MunkeHub 3D viewer:", err);
        if (this.openRow === c.id) {
          // fall back to the static Blizzard render
          this.viewerState = { ...this.viewerState, [c.id]: "static" };
        }
      }
    },
    closeViewer(id) {
      const v = VIEWERS[id];
      if (v) {
        try {
          const gl = v.renderer && v.renderer.context;
          v.destroy();
          if (gl && gl.getExtension) {
            gl.getExtension("WEBGL_lose_context").loseContext();
          }
        } catch (e) {
          /* already gone */
        }
        delete VIEWERS[id];
      }
      if (this.viewerState[id]) {
        const s = { ...this.viewerState };
        delete s[id];
        this.viewerState = s;
      }
    },
    parseGear(c) {
      if (!c.detail) return [];
      try {
        const d = JSON.parse(c.detail);
        return Array.isArray(d) ? d : [];
      } catch {
        return [];
      }
    },
    // Paper-doll ordering: slots in `order`, unknown slots appended to the
    // right column so nothing ever disappears.
    pdSlots(c, order) {
      const gear = this.parseGear(c);
      const bySlot = {};
      gear.forEach((g) => (bySlot[g.slot] = g));
      const picked = order.map((s) => bySlot[s]).filter(Boolean);
      if (order === PD_RIGHT) {
        const known = new Set([...PD_LEFT, ...PD_RIGHT, ...PD_BOTTOM]);
        gear.forEach((g) => {
          if (!known.has(g.slot)) picked.push(g);
        });
      }
      return picked;
    },
    formatPlayed(c) {
      const h = Math.floor((c.played || 0) / 3600);
      return h > 0 ? h + "h" : "—";
    },
    async postAnnouncement() {
      this.posting = true;
      this.postError = "";
      this.postOk = false;
      try {
        await api.createAnnouncement(
          { title: this.newTitle, body: this.newBody },
          this.postToken
        );
        localStorage.setItem("munkehub_token", this.postToken);
        this.postOk = true;
        this.newTitle = "";
        this.newBody = "";
        this.announcements = await api.announcements();
      } catch {
        this.postError = "Post failed — check your token.";
      } finally {
        this.posting = false;
      }
    },
  },
};
</script>

<style>
/* ================================================================
   MunkeHub — WoW-flavoured guild hub
   Dark stone panels, gold trim, class colours, parchment notices
   ================================================================ */
:root {
  color-scheme: dark;
  --gold: #c8a44d;
  --gold-bright: #ffd166;
  --stone: #1c1b1f;
  --stone-light: #26252b;
  --edge: #3a3840;
  --ink: #dcd7cc;
  --muted: #8f8a7e;
}
* {
  box-sizing: border-box;
}
body {
  margin: 0;
  font-family: "Segoe UI", system-ui, -apple-system, sans-serif;
  background: radial-gradient(ellipse at top, #23212a 0%, #131217 70%) fixed;
  color: var(--ink);
}
.page {
  max-width: 1360px;
  margin: 0 auto;
  padding: 1.5rem 1.5rem 3rem;
}

/* ---------------- banner ---------------- */
.banner {
  border: 1px solid var(--gold);
  border-radius: 10px;
  background: linear-gradient(180deg, #2b2933 0%, #1a1920 100%);
  box-shadow: 0 4px 24px rgba(0, 0, 0, 0.5);
  overflow: visible;
  position: relative;
  z-index: 20;
}
.banner-inner {
  display: flex;
  align-items: center;
  gap: 0.8rem;
  padding: 1.4rem 1.5rem 1rem;
  flex-wrap: wrap;
}
.crest {
  font-size: 2.6rem;
  filter: drop-shadow(0 2px 4px rgba(0, 0, 0, 0.6));
}
/* signed in: the crest becomes the character's avatar */
.crest-char {
  position: relative;
  width: 3.1rem;
  height: 3.1rem;
  flex: none;
  border-radius: 50%;
  background: #0e0d12;
  border: 2px solid var(--gold);
  box-shadow: 0 0 0 3px rgba(200, 164, 77, 0.16), 0 2px 8px rgba(0, 0, 0, 0.6);
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  font-size: 1.5rem;
}
.crest-char .crest-glyph {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
}
.crest-char .crest-glyph svg {
  width: 1.7rem;
  height: 1.7rem;
}
.crest-char .crest-img {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
}
/* "Hello, <character>" — unmistakable sign-in confirmation */
.hello-line {
  margin: 0.3rem 0 0;
  font-size: 0.86rem;
  line-height: 1.3;
  color: var(--ink);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.hello-line b {
  font-weight: 700;
}
.hello-sub {
  color: var(--muted);
  font-size: 0.78rem;
}
/* the sub-text is the first thing to go when the header gets tight */
@media (max-width: 1180px) {
  .hello-sub { display: none; }
}
.hello-guest {
  color: var(--muted);
  font-size: 0.8rem;
}
.download-btn {
  align-self: center;
  background: linear-gradient(180deg, #d9b45c, #a8842f);
  border: 1px solid var(--gold);
  border-radius: 6px;
  color: #1a1508;
  font-family: inherit;
  font-weight: 700;
  font-size: 0.9rem;
  padding: 0.55rem 1.1rem;
  text-decoration: none;
  white-space: nowrap;
  cursor: pointer;
  transition: filter 0.15s;
}
.download-btn:hover {
  filter: brightness(1.12);
}
.download-btn.active {
  box-shadow: 0 0 0 2px var(--gold-bright);
}
.download-btn.big {
  font-size: 1.1rem;
  padding: 0.8rem 1.8rem;
}

/* ---------------- who am I (header identity picker) ---------------- */
.whoami {
  display: flex;
  align-items: center;
  gap: 0.45rem;
  flex: 0 1 auto;
  min-width: 0;
  margin-left: auto;
}
.whoami-label {
  font-size: 0.7rem;
  font-weight: 700;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: var(--muted);
  white-space: nowrap;
}
.whoami-select {
  background: #14131a;
  border: 1px solid var(--gold);
  border-radius: 999px;
  color: var(--gold-bright);
  font: inherit;
  font-size: 0.82rem;
  font-weight: 600;
  padding: 0.35rem 0.85rem;
  max-width: 17rem;
  min-width: 0;
  cursor: pointer;
}
.whoami-select:focus {
  outline: none;
  box-shadow: 0 0 0 2px rgba(200, 164, 77, 0.35);
}
.whoami-select option {
  background: #14131a;
  color: var(--ink);
}

/* ---------------- helper health badge (header) ---------------- */
.helper-badge {
  display: flex;
  align-items: center;
  gap: 0.35rem;
  flex: 0 0 auto;
  padding: 0.3rem 0.7rem;
  border-radius: 999px;
  border: 1px solid rgba(255, 255, 255, 0.12);
  background: rgba(255, 255, 255, 0.04);
  font-size: 0.72rem;
  font-weight: 700;
  letter-spacing: 0.04em;
  white-space: nowrap;
  cursor: default;
}
.helper-badge .hb-dot {
  width: 0.45rem;
  height: 0.45rem;
  border-radius: 50%;
  background: var(--muted);
}
.helper-badge.ok {
  border-color: rgba(0, 255, 150, 0.35);
  color: #7dffc4;
}
.helper-badge.ok .hb-dot {
  background: #00ff96;
  box-shadow: 0 0 6px rgba(0, 255, 150, 0.7);
}
.helper-badge.bad {
  border-color: rgba(255, 68, 68, 0.45);
  color: #ff8a8a;
}
.helper-badge.bad .hb-dot {
  background: #ff4444;
  box-shadow: 0 0 6px rgba(255, 68, 68, 0.7);
}
.helper-badge .hb-sub {
  font-weight: 500;
  color: var(--muted);
}
@media (max-width: 900px) {
  .helper-badge .hb-sub { display: none; }
}
/* roster: highlight the row of the character I play */
tr.is-me {
  background: rgba(200, 164, 77, 0.09);
  box-shadow: inset 3px 0 0 var(--gold);
}
.me-badge {
  margin-left: 0.4rem;
  background: rgba(200, 164, 77, 0.18);
  border: 1px solid var(--gold);
  border-radius: 999px;
  color: var(--gold-bright);
  font-size: 0.62rem;
  font-weight: 700;
  letter-spacing: 0.05em;
  padding: 0.02rem 0.4rem;
  text-transform: uppercase;
  vertical-align: middle;
}

/* ---------------- who are you? (first-visit modal) ---------------- */
.id-overlay {
  position: fixed;
  inset: 0;
  z-index: 200;
  background: rgba(8, 7, 11, 0.82);
  backdrop-filter: blur(3px);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 1.2rem;
  overflow-y: auto;
}
.id-modal {
  width: 100%;
  max-width: 30rem;
  background: linear-gradient(180deg, #23212b 0%, #17161d 100%);
  border: 1px solid var(--gold);
  border-radius: 12px;
  box-shadow: 0 18px 60px rgba(0, 0, 0, 0.7);
  padding: 1.6rem 1.5rem 1.3rem;
  text-align: center;
}
.id-crest {
  font-size: 2.4rem;
  line-height: 1;
  filter: drop-shadow(0 2px 6px rgba(0, 0, 0, 0.6));
}
.id-title {
  margin: 0.5rem 0 0.35rem;
  font-size: 1.35rem;
  color: var(--gold-bright);
}
.id-sub {
  margin: 0 0 1.1rem;
  font-size: 0.86rem;
  line-height: 1.55;
  color: var(--muted);
}
.id-chars {
  display: flex;
  flex-direction: column;
  gap: 0.45rem;
  max-height: 46vh;
  overflow-y: auto;
  margin-bottom: 0.9rem;
}
.id-char {
  display: flex;
  align-items: center;
  gap: 0.7rem;
  width: 100%;
  background: #14131a;
  border: 1px solid var(--edge);
  border-radius: 8px;
  padding: 0.55rem 0.7rem;
  color: var(--ink);
  font: inherit;
  text-align: left;
  cursor: pointer;
  transition: border-color 0.12s, background 0.12s, transform 0.12s;
}
.id-char:hover {
  border-color: var(--gold);
  background: rgba(200, 164, 77, 0.1);
  transform: translateX(2px);
}
.id-char-avatar {
  flex: none;
  width: 38px;
  height: 38px;
  border-radius: 50%;
  background: #0e0d12;
  border: 1px solid var(--edge);
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
}
.id-char-avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.id-char-avatar svg {
  width: 22px;
  height: 22px;
}
.id-char-text {
  display: flex;
  flex-direction: column;
  gap: 0.1rem;
  min-width: 0;
}
.id-char-text b {
  font-size: 0.95rem;
}
.id-char-meta {
  font-size: 0.74rem;
  color: var(--muted);
}
.id-char-go {
  margin-left: auto;
  color: var(--gold-bright);
  font-size: 1.1rem;
  opacity: 0.6;
}
.id-char:hover .id-char-go {
  opacity: 1;
}
.id-foot {
  border-top: 1px solid var(--edge);
  padding-top: 0.9rem;
}
.id-guest {
  width: 100%;
  background: transparent;
  border: 1px dashed var(--edge);
  border-radius: 8px;
  color: var(--muted);
  font: inherit;
  font-size: 0.86rem;
  padding: 0.55rem 0.8rem;
  cursor: pointer;
  transition: all 0.12s;
}
.id-guest:hover {
  border-color: var(--gold);
  color: var(--gold-bright);
  background: rgba(200, 164, 77, 0.08);
}
.id-note {
  margin: 0.6rem 0 0;
  line-height: 1.45;
}

/* ---------------- global header search ---------------- */
.global-search {
  margin-left: auto;
  position: relative;
  flex: 0 1 200px;
  min-width: 130px;
}
.gs-input {
  width: 100%;
  background: #14131a;
  border: 1px solid var(--edge);
  border-radius: 999px;
  color: var(--ink);
  padding: 0.5rem 1rem;
  font: inherit;
  font-size: 0.88rem;
}
.gs-input:focus {
  outline: none;
  border-color: var(--gold);
}
.gs-drop {
  position: absolute;
  top: calc(100% + 6px);
  left: 0;
  right: 0;
  z-index: 60;
  max-height: 60vh;
  overflow-y: auto;
  background: var(--stone);
  border: 1px solid var(--gold);
  border-radius: 8px;
  box-shadow: 0 10px 40px rgba(0, 0, 0, 0.6);
  padding: 0.3rem 0;
}
.gs-empty {
  padding: 0.7rem 1rem;
  color: var(--muted);
  font-size: 0.85rem;
}
.gs-group {
  font-size: 0.68rem;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--gold);
  padding: 0.45rem 0.9rem 0.2rem;
  border-top: 1px solid rgba(58, 56, 64, 0.5);
}
.gs-group:first-child { border-top: 0; }
.gs-row {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  width: 100%;
  background: none;
  border: none;
  color: var(--ink);
  font: inherit;
  font-size: 0.85rem;
  padding: 0.3rem 0.9rem;
  cursor: pointer;
  text-align: left;
  text-decoration: none;
}
.gs-row:hover { background: rgba(200, 164, 77, 0.12); }
.gs-ico { flex: none; }
.gs-name { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.gs-sub { flex: none; color: var(--muted); font-size: 0.72rem; }

/* ---------------- setup guide ---------------- */
/* text-heavy tabs stay readable on wide screens */
.guide-intro,
.steps,
.cl-list,
.notice p,
.explain-card,
.helper-steps {
  max-width: 760px;
}
.guide-intro p {
  margin: 0 0 1rem;
  line-height: 1.6;
}
.explain-card {
  background: var(--stone-light);
  border: 1px solid var(--edge);
  border-radius: 8px;
  padding: 0.9rem 1.1rem;
  margin: 0.8rem 0;
}
.explain-card h3 {
  margin: 0 0 0.4rem;
  color: var(--gold-bright);
  font-size: 1rem;
}
.explain-card p {
  margin: 0;
  line-height: 1.55;
  color: var(--ink);
}
.steps-title {
  margin: 1.5rem 0 0.6rem;
  font-family: Georgia, serif;
  color: var(--gold);
  text-transform: uppercase;
  letter-spacing: 0.06em;
  font-size: 1rem;
}
.steps {
  margin: 0;
  padding-left: 1.4rem;
}
.steps li {
  margin: 0.55rem 0;
  line-height: 1.55;
}
/* ---------------- changelog ---------------- */
.cl-current {
  float: right;
  font-size: 0.85rem;
  color: var(--gold-bright);
  letter-spacing: 0.04em;
}
.cl-intro {
  margin: -0.4rem 0 1rem;
  font-size: 0.92rem;
}
.cl-release {
  background: var(--stone-light);
  border: 1px solid var(--edge);
  border-radius: 8px;
  padding: 0.8rem 1.1rem;
  margin: 0.7rem 0;
}
.cl-head {
  display: flex;
  align-items: baseline;
  gap: 0.7rem;
  margin-bottom: 0.35rem;
}
.cl-ver {
  font-family: Georgia, serif;
  font-weight: bold;
  color: var(--gold-bright);
}
.cl-date {
  font-size: 0.82rem;
  color: var(--muted);
}
.cl-list {
  margin: 0;
  padding-left: 1.3rem;
}
.cl-list li {
  margin: 0.3rem 0;
  line-height: 1.5;
}

.steps code {
  background: #131217;
  border: 1px solid var(--edge);
  border-radius: 4px;
  padding: 0.1rem 0.4rem;
  color: var(--gold-bright);
  font-size: 0.88em;
}
.steps code.path {
  display: block;
  margin-top: 0.3rem;
  word-break: break-all;
}
.steps a {
  color: var(--gold-bright);
}
.guide-download {
  margin: 1.6rem 0 1rem;
  text-align: center;
}
.guide-download .small {
  margin-top: 0.5rem;
  font-size: 0.8rem;
}
.helper-steps {
  margin-top: 0.75rem;
}
.helper-steps ol {
  margin: 0 0 0.5rem;
  padding-left: 1.3rem;
}
.helper-steps li {
  margin: 0.3rem 0;
}
.helper-steps code {
  background: #131217;
  border: 1px solid var(--edge);
  border-radius: 4px;
  padding: 0.05rem 0.35rem;
  color: var(--gold-bright);
  font-size: 0.88em;
}
.small {
  font-size: 0.85rem;
}

.titles h1 {
  margin: 0;
  font-family: Georgia, "Times New Roman", serif;
  font-size: 1.75rem;
  letter-spacing: 0.06em;
  color: var(--gold-bright);
  text-shadow: 0 2px 6px rgba(0, 0, 0, 0.8);
}
.titles {
  min-width: 0;
  flex: 0 1 auto;
}
.guild-line {
  margin: 0.2rem 0 0;
  color: var(--muted);
  font-size: 0.95rem;
}
.guild-name {
  color: var(--gold);
  font-weight: 600;
}
.sep {
  margin: 0 0.4rem;
  opacity: 0.5;
}

/* ---------------- tabs ---------------- */
.tabs {
  display: flex;
  border-top: 1px solid var(--edge);
  background: rgba(0, 0, 0, 0.25);
}
.tabs button {
  flex: 1;
  padding: 0.7rem 1rem;
  background: transparent;
  border: none;
  border-right: 1px solid var(--edge);
  color: var(--muted);
  font: inherit;
  font-weight: 600;
  cursor: pointer;
  transition: color 0.15s, background 0.15s;
}
.tabs button:last-child {
  border-right: none;
}
.tabs button:hover {
  color: var(--ink);
}
.tabs button.active {
  color: var(--gold-bright);
  background: rgba(200, 164, 77, 0.1);
  box-shadow: inset 0 -2px 0 var(--gold);
}
/* deal-alert badge on the Auction House tab (watched items on sale) */
.nav-badge {
  display: inline-block;
  margin-left: 0.4rem;
  background: #b3402f;
  color: #fff;
  border-radius: 999px;
  font-size: 0.68rem;
  font-weight: 700;
  min-width: 1.15rem;
  padding: 0.05rem 0.3rem;
  text-align: center;
}
.ah-where {
  color: var(--muted);
  font-size: 0.78rem;
}

/* ---------------- panels ---------------- */
main {
  margin-top: 1.4rem;
}
.panel {
  background: var(--stone);
  border: 1px solid var(--edge);
  border-radius: 10px;
  padding: 1.2rem 1.3rem;
  box-shadow: 0 6px 18px rgba(0, 0, 0, 0.4);
}
.panel-title {
  margin: 0 0 1rem;
  font-family: Georgia, serif;
  font-size: 1.15rem;
  color: var(--gold);
  text-transform: uppercase;
  letter-spacing: 0.08em;
  border-bottom: 1px solid var(--edge);
  padding-bottom: 0.6rem;
}

/* ---------------- dashboard ---------------- */
.dash {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(170px, 1fr));
  gap: 0.8rem;
  margin-bottom: 0.8rem;
}

/* ---------------- your character (personalised dashboard) ---------------- */
.me-panel {
  background: linear-gradient(180deg, rgba(60, 48, 24, 0.35), var(--stone));
  border: 1px solid var(--edge);
  border-top: 2px solid var(--gold);
  border-radius: 10px;
  padding: 1rem 1.1rem;
  margin-bottom: 1rem;
  box-shadow: 0 6px 18px rgba(0, 0, 0, 0.4);
}
.me-head {
  display: flex;
  align-items: center;
  gap: 0.85rem;
  flex-wrap: wrap;
}
.me-avatar {
  width: 52px;
  height: 52px;
  border-radius: 50%;
  border: 2px solid var(--gold);
  background: #131217;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  flex: 0 0 auto;
}
.me-avatar img { width: 100%; height: 100%; object-fit: cover; }
.me-avatar svg { width: 28px; height: 28px; }
.me-id { flex: 1 1 auto; min-width: 0; }
.me-name {
  margin: 0;
  font-family: Georgia, serif;
  font-size: 1.35rem;
  letter-spacing: 0.02em;
}
.me-meta {
  margin: 0.15rem 0 0;
  font-size: 0.85rem;
  color: var(--muted);
}
.me-online {
  font-size: 0.78rem;
  color: var(--muted);
  border: 1px solid var(--edge);
  border-radius: 999px;
  padding: 0.2rem 0.7rem;
  white-space: nowrap;
}
.me-online.on {
  color: #7fd18a;
  border-color: rgba(127, 209, 138, 0.5);
  text-shadow: 0 0 6px rgba(127, 209, 138, 0.6);
}
.me-note { margin: 0.6rem 0 0; }
.me-xp { margin-top: 0.9rem; }
.me-xp-top {
  display: flex;
  justify-content: space-between;
  font-size: 0.78rem;
  color: var(--muted);
  margin-bottom: 0.3rem;
}
.me-xp-num { color: var(--gold-bright); font-variant-numeric: tabular-nums; }
.me-tiles {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(120px, 1fr));
  gap: 0.6rem;
  margin-top: 0.9rem;
}
.me-tile {
  background: rgba(0, 0, 0, 0.25);
  border: 1px solid var(--edge);
  border-radius: 8px;
  padding: 0.6rem 0.7rem;
  display: flex;
  flex-direction: column;
  gap: 0.1rem;
}
.me-tile-num {
  font-family: Georgia, serif;
  font-size: 1.15rem;
  font-weight: 700;
  color: var(--gold-bright);
  font-variant-numeric: tabular-nums;
}
.me-tile-num.me-pos { color: #7fd18a; }
.me-tile-num.me-neg { color: #e08a8a; }
.me-tile-label {
  font-size: 0.68rem;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--muted);
}
.me-tile-sub { text-transform: none; letter-spacing: 0; }
.me-cols {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
  gap: 1rem;
  margin-top: 1rem;
}
.me-col-title {
  margin: 0 0 0.4rem;
  font-size: 0.82rem;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--gold);
}
.me-list {
  margin: 0;
  padding-left: 1.1rem;
  font-size: 0.88rem;
}
.me-list li { margin: 0.25rem 0; line-height: 1.4; }
.me-list a { color: var(--gold-bright); }
.me-list-lvl {
  margin-left: 0.4rem;
  font-size: 0.72rem;
  color: var(--muted);
}
.me-list-note { color: var(--muted); font-size: 0.78rem; }
.me-foot {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem 1.4rem;
  margin-top: 1rem;
  padding-top: 0.8rem;
  border-top: 1px solid var(--edge);
  font-size: 0.82rem;
  color: var(--muted);
}
.me-foot b { color: var(--gold); font-weight: 600; }
.me-prof-skill { color: var(--gold-bright); font-variant-numeric: tabular-nums; }
/* online dot on roster names */
.online-dot {
  color: #555;
  font-size: 0.7rem;
  margin-right: 0.35rem;
  vertical-align: 1px;
}
.online-dot.on {
  color: #7fd18a;
  text-shadow: 0 0 6px rgba(127, 209, 138, 0.8);
}
.mount-bar {
  width: 100%;
  margin-top: 0.35rem;
}
.dash-card {
  background: var(--stone);
  border: 1px solid var(--edge);
  border-top: 2px solid var(--gold);
  border-radius: 8px;
  padding: 0.9rem 1rem;
  display: flex;
  flex-direction: column;
  gap: 0.15rem;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.35);
}
.dash-num {
  font-family: Georgia, serif;
  font-size: 1.6rem;
  font-weight: 700;
  color: var(--gold-bright);
}
.dash-label {
  font-size: 0.72rem;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--muted);
}
.classbar {
  display: flex;
  flex-wrap: wrap;
  gap: 0.45rem;
  margin-bottom: 1rem;
}
.class-chip {
  background: var(--stone);
  border: 1px solid var(--edge);
  border-radius: 999px;
  padding: 0.22rem 0.7rem;
  font-size: 0.78rem;
  font-weight: 600;
}
.hint {
  font-size: 0.75rem;
  color: var(--muted);
  text-transform: none;
  letter-spacing: 0;
  font-family: inherit;
}

/* who is in game right now */
.online-strip {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem;
  background: var(--stone);
  border: 1px solid var(--edge);
  border-left: 3px solid #7fd18a;
  border-radius: 8px;
  padding: 0.55rem 0.8rem;
  margin-bottom: 0.9rem;
}
.os-label {
  font-size: 0.72rem;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: #7fd18a;
  font-weight: 700;
  margin-right: 0.2rem;
}
.os-chip {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  background: #14131a;
  border: 1px solid var(--edge);
  border-radius: 999px;
  padding: 0.15rem 0.6rem 0.15rem 0.2rem;
}
.os-chip .avatar { width: 26px; height: 26px; margin-right: 0; }
.os-chip .avatar svg { width: 16px; height: 16px; }
.os-chip .avatar img { padding: 2px; }
.os-name { font-size: 0.82rem; font-weight: 700; }

/* ---------------- guild pulse (activity feed) ---------------- */
.pulse {
  background: var(--stone);
  border: 1px solid var(--edge);
  border-left: 3px solid var(--gold);
  border-radius: 8px;
  padding: 0.7rem 0.9rem;
  margin-bottom: 0.9rem;
}
.pulse-head {
  display: flex;
  align-items: baseline;
  gap: 0.6rem;
  margin-bottom: 0.5rem;
  flex-wrap: wrap;
}
.pulse-title {
  font-size: 0.95rem;
  margin: 0;
  color: var(--gold-bright);
}
.pulse-sub {
  font-size: 0.72rem;
  color: var(--muted);
  text-transform: uppercase;
  letter-spacing: 0.06em;
}
.pulse-new {
  font-size: 0.68rem;
  font-weight: 700;
  color: #14131a;
  background: var(--gold-bright);
  border-radius: 999px;
  padding: 0.05rem 0.45rem;
  text-transform: uppercase;
  letter-spacing: 0.04em;
}
.pulse-filters {
  margin-left: auto;
  display: flex;
  gap: 0.3rem;
  flex-wrap: wrap;
}
.chip.sm {
  font-size: 0.7rem;
  padding: 0.12rem 0.5rem;
}
.pulse-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
}
.pulse-item {
  display: flex;
  align-items: baseline;
  gap: 0.5rem;
  font-size: 0.84rem;
  padding: 0.22rem 0.3rem;
  border-bottom: 1px solid rgba(255, 255, 255, 0.04);
  border-radius: 4px;
  cursor: pointer;
  transition: background 0.12s;
}
.pulse-item:hover { background: rgba(255, 255, 255, 0.05); }
.pulse-item:last-child { border-bottom: none; }
.pulse-item.is-new { background: rgba(212, 175, 55, 0.09); }
.pulse-item.is-new .pulse-when { color: var(--gold-bright); font-weight: 700; }
.pulse-empty { margin: 0.3rem 0 0; }
.pulse-ico { flex: 0 0 auto; width: 1.2rem; text-align: center; }
.pulse-body { flex: 1 1 auto; min-width: 0; }
.pulse-actor { color: var(--gold-bright); margin-right: 0.3rem; }
.pulse-text { color: var(--muted); }
.pulse-subject {
  color: var(--text);
  margin-left: 0.3rem;
  font-style: italic;
}
.pulse-when {
  flex: 0 0 auto;
  font-size: 0.72rem;
  color: var(--muted);
  white-space: nowrap;
}

/* flash the card a pulse row jumped to */
.pulse-flash {
  animation: pulseFlash 1.6s ease-out;
}
@keyframes pulseFlash {
  0%   { box-shadow: 0 0 0 2px var(--gold-bright); background: rgba(212, 175, 55, 0.18); }
  100% { box-shadow: 0 0 0 0 transparent; background: transparent; }
}

/* class composition chart */
.classchart {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
  gap: 0.45rem 1.2rem;
  margin-bottom: 1rem;
}
.cc-row {
  display: grid;
  grid-template-columns: 88px 1fr auto;
  align-items: center;
  gap: 0.5rem;
  font-size: 0.82rem;
}
.cc-name { font-weight: 700; }
.cc-track {
  height: 8px;
  background: #14131a;
  border: 1px solid var(--edge);
  border-radius: 999px;
  overflow: hidden;
}
.cc-fill { height: 100%; border-radius: 999px; }
.cc-count { color: var(--muted); font-size: 0.75rem; white-space: nowrap; }

/* ---------------- quest helper ---------------- */
.quest-advice {
  background: var(--stone);
  border: 1px solid var(--edge);
  border-top: 2px solid var(--gold);
  border-radius: 8px;
  padding: 0.9rem 1rem;
  margin-bottom: 1rem;
}
.qa-summary {
  color: var(--ink);
  margin-bottom: 0.7rem;
  line-height: 1.5;
}
.qa-next {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 0.5rem;
  background: rgba(212, 175, 55, 0.08);
  border: 1px solid var(--gold);
  border-radius: 8px;
  padding: 0.55rem 0.8rem;
  margin-bottom: 0.8rem;
}
.qa-label {
  font-size: 0.7rem;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--gold);
  font-weight: 700;
}
.qa-next-title { color: var(--gold-bright); font-size: 1.02rem; }
.qa-why { color: var(--muted); font-size: 0.85rem; }
.qa-cols {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: 0.8rem;
}
.qa-col h4 {
  font-size: 0.78rem;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--muted);
  margin-bottom: 0.4rem;
}
.qa-item {
  display: flex;
  flex-direction: column;
  padding: 0.3rem 0;
  border-bottom: 1px solid rgba(58, 56, 64, 0.5);
}
.qa-item:last-child { border-bottom: 0; }
.qa-item b { font-size: 0.9rem; }
.qa-item span { color: var(--muted); font-size: 0.8rem; }
.qa-avoid .qa-item b { color: #e0a34a; }
.qa-turnin .qa-item b { color: #7fd18a; }
.qa-drop .qa-item b { color: #c98bd8; }

/* level-up ETA card */
.eta-card {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.6rem 1.4rem;
  background: var(--stone);
  border: 1px solid var(--edge);
  border-left: 3px solid var(--gold);
  border-radius: 8px;
  padding: 0.7rem 1rem;
  margin-bottom: 1rem;
}
.eta-main { display: flex; align-items: baseline; gap: 0.5rem; }
.eta-num {
  font-size: 1.5rem;
  font-weight: 800;
  color: var(--gold-bright);
  font-variant-numeric: tabular-nums;
}
.eta-label { font-size: 0.85rem; color: var(--ink); font-weight: 600; }
.eta-facts {
  display: flex;
  flex-direction: column;
  gap: 0.1rem;
  font-size: 0.8rem;
  color: var(--muted);
}

/* leveling talent hints (method.gg facts) */
.talent-card {
  background: var(--stone);
  border: 1px solid var(--edge);
  border-radius: 8px;
  padding: 0.7rem 1rem;
  margin-bottom: 1rem;
}
.talent-card .quest-h3 { margin-top: 0; }
.talent-spec {
  font-size: 0.8rem;
  color: var(--gold-bright);
  font-weight: 700;
  margin-bottom: 0.3rem;
}
.talent-hint { font-size: 0.9rem; line-height: 1.5; }

/* coming up: unlocks in the next 10 levels */
.unlock-card {
  background: var(--stone);
  border: 1px solid var(--edge);
  border-radius: 8px;
  padding: 0.7rem 1rem;
  margin-bottom: 1rem;
}
.unlock-card .quest-h3 { margin-top: 0; }
.unlock-row {
  display: grid;
  grid-template-columns: 44px auto 1fr;
  gap: 0.6rem;
  align-items: baseline;
  padding: 0.3rem 0;
  border-bottom: 1px solid rgba(58, 56, 64, 0.5);
  font-size: 0.88rem;
}
.unlock-row:last-of-type { border-bottom: 0; }
.unlock-spell { font-weight: 700; color: var(--gold-bright); }
.unlock-note { color: var(--muted); font-size: 0.8rem; }

.quest-h3 {
  font-size: 0.95rem;
  color: var(--gold-bright);
  margin: 1rem 0 0.5rem;
}
.quest-card {
  background: #16151a;
  border: 1px solid var(--edge);
  border-left: 3px solid var(--gold);
  border-radius: 8px;
  padding: 0.6rem 0.8rem;
  margin-bottom: 0.55rem;
}
.quest-card.complete { border-left-color: #7fd18a; }
.quest-card.failed { border-left-color: #e05d5d; opacity: 0.75; }
.qc-head {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 0.5rem;
}
.qc-level {
  font-weight: 700;
  font-size: 0.85rem;
  min-width: 1.6rem;
  text-align: center;
  background: #14131a;
  border: 1px solid var(--edge);
  border-radius: 4px;
  padding: 0.05rem 0.3rem;
}
.qd-green { color: #40c040; }
.qd-yellow { color: #ffd100; }
.qd-orange { color: #ff8000; }
.qd-grey { color: #9d9d9d; }
.qc-title { font-size: 0.95rem; }
.qc-tag {
  font-size: 0.68rem;
  text-transform: uppercase;
  color: #ff9020;
  border: 1px solid #ff9020;
  border-radius: 999px;
  padding: 0 0.4rem;
}
.qc-done { color: #7fd18a; font-size: 0.8rem; font-weight: 700; }
.qc-failed { color: #e05d5d; font-size: 0.8rem; }
.qc-new {
  font-size: 0.62rem;
  font-weight: 800;
  letter-spacing: 0.06em;
  color: #0d0d10;
  background: #7fd18a;
  border-radius: 3px;
  padding: 0.05rem 0.3rem;
}
.qc-dungeon {
  font-size: 0.68rem;
  color: #6fb7ff;
  border: 1px solid #6fb7ff;
  border-radius: 999px;
  padding: 0 0.4rem;
}
.qc-lfm { font-size: 0.72rem; margin-left: auto; }
.qc-group {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.35rem;
  margin-top: 0.35rem;
  font-size: 0.78rem;
}
.qc-group-label { color: var(--muted); font-weight: 700; }
.qc-mate {
  color: var(--muted);
  background: #14131a;
  border: 1px solid var(--edge);
  border-radius: 999px;
  padding: 0.05rem 0.5rem;
}
.qc-mate.on { color: #7fd18a; border-color: rgba(127, 209, 138, 0.5); }
.qc-mate i { font-style: normal; opacity: 0.7; font-size: 0.72rem; }
.qc-group-none { color: var(--muted); font-style: italic; }
.ql-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.6rem;
  margin-top: 1rem;
}
.ql-head .quest-h3 { margin: 0; }
.qc-objs { margin-top: 0.4rem; }
.qc-obj {
  display: grid;
  grid-template-columns: 1fr auto auto;
  gap: 0.2rem 0.6rem;
  align-items: center;
  font-size: 0.85rem;
  padding: 0.15rem 0;
}
.qc-obj.done .qc-obj-text { color: #7fd18a; }
.qc-obj-count { color: var(--muted); font-size: 0.78rem; }
.qc-bag { font-size: 0.72rem; color: var(--gold-bright); }
.qc-bar {
  grid-column: 1 / -1;
  height: 4px;
  background: #14131a;
  border: 1px solid var(--edge);
  border-radius: 999px;
  overflow: hidden;
}
.qc-fill { height: 100%; background: var(--gold); }
.qc-obj.done .qc-fill { background: #7fd18a; }

/* where to go: leveling route brackets */
.route-card {
  background: var(--stone);
  border: 1px solid var(--edge);
  border-radius: 8px;
  padding: 0.7rem 1rem;
  margin-bottom: 1rem;
}
.route-row {
  display: grid;
  grid-template-columns: 64px 1fr;
  gap: 0.6rem;
  padding: 0.4rem 0;
  border-bottom: 1px solid rgba(58, 56, 64, 0.5);
  align-items: start;
}
.route-row:last-of-type { border-bottom: 0; }
.route-lvl {
  font-weight: 700;
  font-size: 0.82rem;
  color: var(--gold-bright);
  background: #14131a;
  border: 1px solid var(--edge);
  border-radius: 4px;
  text-align: center;
  padding: 0.1rem 0.2rem;
}
.route-body { display: flex; flex-direction: column; gap: 0.15rem; }
.route-zones { font-size: 0.9rem; font-weight: 600; }
.route-dungeons { font-size: 0.78rem; color: var(--muted); }
.route-note { font-size: 0.78rem; color: #7fd18a; }
.route-src { font-size: 0.7rem; color: var(--muted); margin-top: 0.5rem; }

/* roster tools: search + filters + copy */
.roster-tools {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem;
  margin-bottom: 0.8rem;
}
.rt-search {
  flex: 1 1 220px;
  min-width: 180px;
  background: #14131a;
  border: 1px solid var(--edge);
  border-radius: 999px;
  color: var(--ink);
  padding: 0.35rem 0.9rem;
  font: inherit;
  font-size: 0.85rem;
}
.rt-search:focus { outline: none; border-color: var(--gold); }
.rt-count {
  margin-left: auto;
  font-size: 0.75rem;
  color: var(--muted);
}
.roster th { cursor: pointer; user-select: none; }
.roster th:hover { color: var(--gold); }
.roster th.sorted { color: var(--gold-bright); }
.sort-arrow { font-size: 0.65rem; margin-left: 0.25rem; }

/* ---------------- roster ---------------- */
.roster {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.92rem;
}
.roster th,
.roster td {
  text-align: left;
  padding: 0.55rem 0.6rem;
  border-bottom: 1px solid var(--edge);
}
.roster th {
  color: var(--muted);
  font-weight: 600;
  font-size: 0.75rem;
  text-transform: uppercase;
  letter-spacing: 0.05em;
}
.roster tbody tr:hover {
  background: rgba(255, 255, 255, 0.03);
}
.roster tr.clickable {
  cursor: pointer;
}
.chevron {
  display: inline-block;
  width: 1em;
  color: var(--gold);
  transition: transform 0.15s;
}
.avatar {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 34px;
  border-radius: 50%;
  background: #131217;
  border: 2px solid currentColor;
  margin-right: 0.55rem;
  vertical-align: middle;
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.45);
}
.avatar svg {
  display: block;
}
.avatar img {
  display: block;
  width: 100%;
  height: 100%;
  border-radius: 50%;
  object-fit: cover;
  padding: 3px; /* keep the icon off the class-coloured ring */
}
.chevron.open {
  transform: rotate(90deg);
}

/* ---------------- expandable detail ---------------- */
.detail-row td {
  padding: 0 !important;
  border-bottom: 1px solid var(--edge);
}
.detail-panel {
  background: #16151a;
  border-left: 3px solid var(--gold);
  padding: 0.9rem 1.1rem;
}
.detail-core {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(140px, 1fr));
  gap: 0.6rem;
  margin-bottom: 0.8rem;
}
.detail-item {
  display: flex;
  flex-direction: column;
}
.detail-k {
  font-size: 0.7rem;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--muted);
}
.detail-v {
  color: var(--ink);
  font-weight: 600;
}
/* ---------------- armory hero ---------------- */
.armory-hero {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.8rem;
  background: linear-gradient(180deg, #1b2430, #141a22);
  border: 1px solid var(--edge);
  border-radius: 8px;
  padding: 0.8rem 1rem;
  margin-bottom: 0.8rem;
}
.ah-left {
  display: flex;
  align-items: center;
  gap: 0.8rem;
  min-width: 0;
}
.ah-avatar {
  width: 56px;
  height: 56px;
  border-radius: 8px;
  border: 2px solid var(--gold);
  background: #131217;
  object-fit: cover;
  padding: 3px;
  flex: none;
}
.ah-meta {
  margin: 0;
  font-size: 0.72rem;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--muted);
}
.ah-name {
  margin: 0.1rem 0;
  font-family: Georgia, serif;
  font-size: 1.5rem;
  color: var(--gold-bright);
  line-height: 1.1;
}
.ah-sub {
  margin: 0;
  font-size: 0.8rem;
  color: var(--muted);
}
.ah-spec {
  display: inline-block;
  margin-left: 0.5rem;
  padding: 0.05rem 0.5rem;
  background: #23303f;
  border: 1px solid var(--edge);
  border-radius: 999px;
  color: var(--ink);
}
.ah-stats {
  display: flex;
  gap: 1.4rem;
}
.ah-stat {
  display: flex;
  flex-direction: column;
  align-items: center;
}
.ah-stat b {
  font-size: 2rem;
  line-height: 1;
  color: var(--gold-bright);
}
.ah-stat span {
  font-size: 0.65rem;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--muted);
}

/* ---------------- paper doll (armory style) ---------------- */
.paperdoll {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
  gap: 0.7rem;
  align-items: start;
}
/* weapons row spans all columns, under the character render */
.pd-bottom {
  grid-column: 1 / -1;
  display: flex;
  justify-content: center;
  gap: 0.5rem;
}
.pd-col {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  min-width: 0;
}
/* slots hug the character render on both sides — the left column aligns
   right (toward the viewer), the right column already sits next to it */
.pd-left { align-items: flex-end; }
.pd-right { align-items: flex-start; }
.pd-center {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: flex-end;
  min-width: 220px;
  min-height: 340px;
}
.pd-render {
  max-height: 420px;
  max-width: 100%;
  object-fit: contain;
  filter: drop-shadow(0 6px 14px rgba(0, 0, 0, 0.55));
}
.pd-avatar {
  width: 96px;
  height: 96px;
  border-radius: 50%;
  border: 2px solid var(--gold);
  background: #131217;
  object-fit: cover;
  padding: 4px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.5);
}
.pd-avatar.pd-glyph {
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--gold);
}
.pd-avatar.pd-glyph svg {
  width: 48px;
  height: 48px;
}

/* 3D model viewer (wowhead ZamModelViewer) — drag to rotate, scroll to zoom */
.pd-mv {
  width: 360px;
  height: 400px;
  position: relative;
  border-radius: 8px;
  overflow: hidden;
  background: radial-gradient(ellipse at 50% 35%, #26252d 0%, #141318 78%);
}
.pd-mv.loading::after {
  content: "Summoning 3D model…";
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--muted);
  font-size: 0.85rem;
}
/* gear icon link: fills the slot, wowhead tooltip on hover */
.gear-link {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
}

/* --- Character / Talents sub-tabs --- */
.sheet-tabs {
  display: flex;
  gap: 0.5rem;
  margin: 0.9rem 0 0.8rem;
  border-bottom: 1px solid var(--edge);
  padding-bottom: 0.5rem;
}
.sheet-tabs button {
  background: #14131a;
  border: 1px solid var(--edge);
  color: var(--muted);
  padding: 0.35rem 1.1rem;
  border-radius: 6px 6px 0 0;
  cursor: pointer;
  font: inherit;
  font-size: 0.85rem;
}
.sheet-tabs button:hover {
  color: var(--ink);
}
.sheet-tabs button.active {
  color: var(--gold-bright);
  border-color: var(--gold);
  background: #1d1b22;
}

/* --- Talent trees (armory look: gold/green/brown gradients) --- */
.trees {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(265px, 1fr));
  gap: 1.4rem;
}
.tree h3 {
  display: flex;
  align-items: baseline;
  gap: 0.5rem;
  margin: 0 0 12px;
  font-size: 1.05rem;
  font-weight: 700;
  color: #fff;
}
.tree h3 span {
  font-size: 1.35rem;
  font-weight: 800;
  color: #ffe2a6;
}
.tal-grid {
  position: relative;
  margin: 0 auto;
}
/* connector lines between prereq and talent */
.tal-grid .link {
  position: absolute;
  background: rgba(168, 188, 203, 0.25);
  border-radius: 1px;
}
.tal {
  position: absolute;
  display: block;
  box-sizing: border-box;
  width: 43px;
  height: 43px;
  padding: 2px;
  margin: 8.4px; /* centers the 43px box inside the 60px cell */
  border-radius: 4px;
  color: var(--ink);
}
.tal img {
  display: block;
  width: 39px;
  height: 39px;
  border-radius: 2px;
}
.tal.off {
  background: linear-gradient(145deg, rgb(138, 114, 80), rgb(58, 43, 22));
  box-shadow: 0 0 0 1px #0d0904, 0 3px 6px rgba(0, 0, 0, 0.45);
}
.tal.part {
  background: linear-gradient(145deg, rgb(125, 255, 106), rgb(28, 138, 16));
  box-shadow: 0 0 0 1px #000, 0 0 8px rgba(30, 255, 0, 0.35);
}
.tal.max {
  background: linear-gradient(145deg, rgb(247, 226, 173), rgb(176, 138, 74) 45%, rgb(111, 79, 39));
  box-shadow: 0 0 0 1px #000, 0 0 10px rgba(247, 226, 173, 0.45);
}
/* --- Guides section --- */
/* rail (left) + content (right) — rail sticks while reading on wide screens */
.guides-layout {
  display: grid;
  grid-template-columns: 210px minmax(0, 1fr);
  gap: 1.4rem;
  align-items: start;
}
.guides-rail {
  position: sticky;
  top: 1rem;
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}
.rail-item {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  width: 100%;
  background: transparent;
  border: 1px solid transparent;
  border-radius: 8px;
  color: var(--muted);
  font: inherit;
  font-size: 0.88rem;
  padding: 0.4rem 0.6rem;
  cursor: pointer;
  text-align: left;
  transition: all 0.12s ease;
}
.rail-item:hover {
  color: var(--ink);
  border-color: var(--edge);
}
.rail-item.active {
  color: var(--gold-bright);
  background: rgba(200, 164, 77, 0.1);
  border-color: var(--gold);
  font-weight: 700;
}
.rail-icon {
  width: 22px;
  height: 22px;
  border: 1px solid var(--edge);
  border-radius: 4px;
  background: #0e0d11;
  padding: 1px;
  flex: none;
}
.rail-item.active .rail-icon {
  border-color: var(--gold);
}
.rail-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rail-pct {
  font-size: 0.68rem;
  font-weight: 700;
  color: var(--gold-bright);
  background: rgba(200, 164, 77, 0.14);
  border-radius: 999px;
  padding: 0.05rem 0.4rem;
}
.guide-head {
  align-items: flex-start;
}
.guide-headtext {
  flex: 1;
  min-width: 0;
}
/* progress tracker (tier checkboxes) */
.guide-progress {
  margin-left: auto;
  flex: none;
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 0.25rem;
  min-width: 130px;
}
.gp-bar {
  width: 130px;
  height: 8px;
  background: #14131a;
  border: 1px solid var(--edge);
  border-radius: 999px;
  overflow: hidden;
}
.gp-fill {
  height: 100%;
  background: linear-gradient(90deg, var(--gold), var(--gold-bright));
  border-radius: 999px;
  transition: width 0.25s ease;
}
.gp-label {
  font-size: 0.7rem;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--muted);
}
/* tier checkbox inside range badges */
.tier-check {
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
  cursor: pointer;
  user-select: none;
}
.tier-check input {
  accent-color: var(--gold);
  width: 14px;
  height: 14px;
  margin: 0;
  cursor: pointer;
}
.tier-check input:checked + span {
  text-decoration: line-through;
  opacity: 0.55;
}
/* inside .step-head the badge is the head itself — no nested badge */
.step-head .tier-check span {
  background: none;
  border: none;
  padding: 0;
  font-size: inherit;
  color: inherit;
}
/* guild crafters line */
.guide-crafters {
  display: flex;
  flex-wrap: wrap;
  gap: 0.35rem;
  align-items: baseline;
  background: rgba(200, 164, 77, 0.06);
  border: 1px solid rgba(200, 164, 77, 0.3);
  border-radius: 8px;
  padding: 0.5rem 0.8rem;
  margin-bottom: 0.8rem;
  font-size: 0.85rem;
}
.gc-label {
  color: var(--gold);
  font-size: 0.75rem;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  margin-right: 0.15rem;
}
/* profession selector chips */
.guide-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 0.45rem;
  margin-bottom: 1rem;
}
.chip {
  background: #14131a;
  border: 1px solid var(--edge);
  color: var(--muted);
  padding: 0.3rem 0.9rem;
  border-radius: 999px;
  cursor: pointer;
  font: inherit;
  font-size: 0.82rem;
  transition: all 0.12s ease;
}
.chip:hover {
  color: var(--ink);
  border-color: var(--gold);
}
.chip.active {
  color: #14131a;
  background: var(--gold);
  border-color: var(--gold-bright);
  font-weight: 700;
}
/* collapsible guide sections */
.gsec {
  border-top: 1px solid rgba(58, 56, 64, 0.6);
  padding-top: 0.15rem;
}
.gsec:first-of-type {
  border-top: 0;
}
summary.guide-h4 {
  cursor: pointer;
  list-style: none;
  user-select: none;
}
summary.guide-h4::-webkit-details-marker {
  display: none;
}
summary.guide-h4::after {
  content: " ▸";
  color: var(--gold);
  font-size: 0.8em;
}
details[open] > summary.guide-h4::after {
  content: " ▾";
}
.guide {
  border-top: 1px solid var(--edge);
  padding-top: 1.1rem;
  margin-top: 1.1rem;
}
.guide:first-of-type {
  border-top: 0;
  margin-top: 0.3rem;
  padding-top: 0;
}
.guide-head {
  display: flex;
  gap: 0.9rem;
  align-items: center;
  margin-bottom: 0.6rem;
}
.guide-icon {
  width: 44px;
  height: 44px;
  border: 2px solid var(--gold);
  border-radius: 6px;
  background: #0e0d11;
  padding: 2px;
}
.guide-title {
  margin: 0;
  font-size: 1.15rem;
  color: var(--gold-bright);
}
.guide-blurb {
  margin: 0.2rem 0 0;
  color: var(--muted);
  font-size: 0.85rem;
}
.guide-h4 {
  margin: 1.1rem 0 0.5rem;
  font-size: 0.95rem;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--gold);
}
.guide-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.85rem;
}
.guide-table th {
  text-align: left;
  color: var(--muted);
  font-weight: 600;
  font-size: 0.72rem;
  text-transform: uppercase;
  padding: 0.35rem 0.6rem;
  border-bottom: 1px solid var(--edge);
}
.guide-table td {
  padding: 0.4rem 0.6rem;
  border-bottom: 1px solid rgba(58, 56, 64, 0.5);
}
.guide-table a {
  color: var(--ink);
}
.guide-table a:hover {
  color: var(--gold-bright);
}
.nowrap {
  white-space: nowrap;
}
.coords {
  color: var(--muted);
  font-family: Consolas, monospace;
  font-size: 0.78rem;
}

/* ---------------- auction house ---------------- */
.ah-dash {
  grid-template-columns: repeat(4, 1fr);
}
/* "1870g 61s 2c" is long — keep it on one line in the card */
.ah-money {
  font-size: 1.15rem;
  white-space: nowrap;
}
.guide-table .num {
  text-align: right;
}
.ah-item {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}
.ah-item img {
  width: 22px;
  height: 22px;
  border-radius: 3px;
  flex: none;
}
.ah-sub {
  color: var(--muted);
  font-size: 0.72rem;
  margin-left: 0.35rem;
}
.ah-under {
  color: #7fd18a;
  font-weight: 700;
}
.ah-gold {
  color: var(--gold-bright);
  font-weight: 700;
}
.ah-below {
  color: #e07a7a;
}
.ah-note {
  font-size: 0.8rem;
  color: var(--muted);
  margin: 0.4rem 0 0.7rem;
}
.ah-days {
  display: inline-flex;
  gap: 0.4rem;
  margin-left: 0.6rem;
}
.ah-days .chip {
  padding: 0.15rem 0.6rem;
  font-size: 0.72rem;
}
.ah-search {
  background: #14131a;
  border: 1px solid var(--edge);
  border-radius: 6px;
  color: var(--ink);
  font: inherit;
  font-size: 0.85rem;
  padding: 0.35rem 0.7rem;
  width: 240px;
  max-width: 100%;
}
.ah-search:focus {
  outline: none;
  border-color: var(--gold);
}

/* ---------------- craft planner ---------------- */
.craft-known {
  color: #7fd18a;
  font-weight: 700;
}
.craft-unknown {
  color: #e07a7a;
}
/* ---------------- gold tab ---------------- */
.gold-scan {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  flex-wrap: wrap;
  background: var(--stone-light);
  border: 1px solid var(--edge);
  border-radius: 8px;
  padding: 0.5rem 0.8rem;
  margin-bottom: 0.8rem;
  font-size: 0.85rem;
}
.gs-dot {
  width: 9px;
  height: 9px;
  border-radius: 50%;
  background: #e07a7a;
  flex: none;
}
.gs-dot.live { background: #7fd18a; box-shadow: 0 0 6px rgba(127, 209, 138, 0.8); }
.gs-wait {
  color: var(--gold-bright);
  background: rgba(200, 164, 77, 0.12);
  border: 1px solid rgba(200, 164, 77, 0.4);
  border-radius: 999px;
  padding: 0.05rem 0.5rem;
  font-size: 0.78rem;
}
.gs-check {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  font-size: 0.82rem;
  color: var(--muted);
  cursor: pointer;
  user-select: none;
}
.gs-check input { accent-color: var(--gold); cursor: pointer; }
.gold-health {
  display: flex;
  align-items: center;
  gap: 0.9rem;
  flex-wrap: wrap;
  background: var(--stone-light);
  border: 1px solid var(--edge);
  border-radius: 8px;
  padding: 0.4rem 0.8rem;
  margin-bottom: 0.8rem;
  font-size: 0.82rem;
}
.gh-title { color: var(--muted); font-weight: 600; }
.gh-item { display: inline-flex; align-items: center; gap: 0.3rem; }
.gh-dot { width: 9px; height: 9px; border-radius: 50%; background: #e07a7a; flex: none; }
.gh-item.ok .gh-dot { background: #7fd18a; box-shadow: 0 0 6px rgba(127,209,138,0.8); }
.gh-item.warn .gh-dot { background: var(--gold-bright); }
.gh-hint { color: var(--muted); font-size: 0.75rem; margin-left: auto; }
.gs-live-dot {
  display: inline-block;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #7fd18a;
  box-shadow: 0 0 6px rgba(127, 209, 138, 0.9);
  margin-left: 0.3rem;
}
.gold-chips { margin-bottom: 0.8rem; }
.gold-add {
  display: flex;
  gap: 0.4rem;
  flex-wrap: wrap;
  margin: 0.4rem 0 0.8rem;
}
.gold-num { width: 110px; flex: none; }
.gold-hit { background: rgba(127, 209, 138, 0.08); }
.gold-hit-tag { color: #7fd18a; font-weight: 700; }
.gold-done td { opacity: 0.5; text-decoration: line-through; }
.gold-totals {
  display: flex;
  gap: 1.4rem;
  flex-wrap: wrap;
  background: var(--stone-light);
  border: 1px solid var(--edge);
  border-radius: 8px;
  padding: 0.5rem 0.9rem;
  margin-bottom: 0.8rem;
  font-size: 0.88rem;
}
.ah-select {
  background: #14131a;
  border: 1px solid var(--edge);
  border-radius: 6px;
  color: var(--ink);
  font: inherit;
  font-size: 0.85rem;
  margin-right: 0.6rem;
  padding: 0.3rem 0.5rem;
}
.ah-select:focus {
  outline: none;
  border-color: var(--gold);
}
.ah-credit {
  margin-top: 1rem;
  font-size: 0.72rem;
  color: var(--muted);
  text-align: center;
}
/* ---------------- Guild Board ---------------- */
.board-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.8rem;
  flex-wrap: wrap;
  margin-bottom: 0.8rem;
}
.board-form {
  display: flex;
  gap: 0.5rem;
  flex-wrap: wrap;
  padding: 0.6rem 0;
}
.board-form input {
  background: #14131a;
  border: 1px solid var(--edge);
  border-radius: 6px;
  color: var(--ink);
  font: inherit;
  font-size: 0.85rem;
  padding: 0.35rem 0.7rem;
  flex: 1;
  min-width: 140px;
}
.board-form input:focus {
  outline: none;
  border-color: var(--gold);
}
.board-form .qty-input {
  flex: 0 0 70px;
  min-width: 70px;
}
.board-form button {
  background: linear-gradient(180deg, #d9b45c, #a8842f);
  border: 1px solid var(--gold);
  border-radius: 6px;
  color: #1a1508;
  font: inherit;
  font-weight: 700;
  font-size: 0.82rem;
  padding: 0.35rem 0.9rem;
  cursor: pointer;
}
.board-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.8rem;
  flex-wrap: wrap;
  background: var(--stone-light);
  border: 1px solid var(--edge);
  border-radius: 8px;
  padding: 0.65rem 0.9rem;
  margin-bottom: 0.55rem;
}
.board-card.done {
  opacity: 0.55;
}
.board-card.done .bc-main b {
  text-decoration: line-through;
}
.bc-main {
  display: flex;
  align-items: baseline;
  gap: 0.6rem;
  flex-wrap: wrap;
  min-width: 0;
}
.bc-when {
  color: var(--gold-bright);
  font-size: 0.8rem;
}
.bc-note {
  color: var(--muted);
  font-size: 0.8rem;
}
.bc-side,
.bc-rsvp {
  display: flex;
  align-items: center;
  gap: 0.4rem;
  flex-wrap: wrap;
}
.bc-claim {
  color: var(--gold-bright);
  font-size: 0.82rem;
}
.bc-done {
  color: #7fd18a;
  font-weight: 700;
  font-size: 0.82rem;
}
.rsvp-btn {
  background: #14131a;
  border: 1px solid var(--edge);
  border-radius: 6px;
  color: var(--muted);
  font: inherit;
  font-size: 0.78rem;
  padding: 0.25rem 0.6rem;
  cursor: pointer;
  transition: all 0.12s;
}
.rsvp-btn:hover {
  border-color: var(--gold);
  color: var(--ink);
}
.rsvp-btn.on {
  background: rgba(200, 164, 77, 0.15);
  border-color: var(--gold);
  color: var(--gold-bright);
  font-weight: 700;
}
.rsvp-btn.maybe.on {
  background: rgba(247, 226, 173, 0.12);
  border-color: rgba(247, 226, 173, 0.5);
  color: #ffe2a6;
}
.rsvp-btn.no.on {
  background: rgba(224, 122, 122, 0.12);
  border-color: rgba(224, 122, 122, 0.5);
  color: #e07a7a;
}
/* raid roles: tank / heal / dps sign-ups on event cards */
.role-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.4rem;
  margin-top: 0.5rem;
}
.role-label {
  font-size: 0.75rem;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--muted);
  font-weight: 700;
}
.role-chip {
  background: #14131a;
  border: 1px solid var(--edge);
  border-radius: 999px;
  color: var(--muted);
  font: inherit;
  font-size: 0.78rem;
  padding: 0.15rem 0.65rem;
  cursor: pointer;
  transition: all 0.12s;
}
.role-chip:hover {
  border-color: var(--gold);
  color: var(--ink);
}
.role-chip.on {
  background: rgba(200, 164, 77, 0.15);
  border-color: var(--gold);
  color: var(--gold-bright);
  font-weight: 700;
}
.role-chip i {
  font-style: normal;
  margin-left: 0.35rem;
  font-size: 0.72rem;
  opacity: 0.8;
}
.role-break {
  margin-top: 0.4rem;
  font-size: 0.78rem;
  color: var(--muted);
}
/* ---------------- item popup ---------------- */
.popup-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.65);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 50;
  padding: 1rem;
}
.item-popup {
  background: var(--stone);
  border: 1px solid var(--gold);
  border-radius: 10px;
  padding: 1.1rem 1.3rem;
  width: 100%;
  max-width: 520px;
  box-shadow: 0 10px 40px rgba(0, 0, 0, 0.6);
}
.popup-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.6rem;
  margin-bottom: 0.7rem;
}
.popup-head h3 {
  margin: 0;
  color: var(--gold-bright);
  font-family: Georgia, serif;
}
.popup-stats {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 0.5rem;
  margin-bottom: 0.8rem;
}
.popup-stat {
  background: var(--stone-light);
  border: 1px solid var(--edge);
  border-top: 2px solid var(--gold);
  border-radius: 6px;
  padding: 0.5rem 0.6rem;
  display: flex;
  flex-direction: column;
  gap: 0.1rem;
}
.popup-stat .dash-num {
  font-size: 1rem;
}
.popup-spark {
  width: 100%;
  height: 60px;
  margin-bottom: 0.6rem;
}
.popup-spark polyline {
  fill: none;
  stroke: var(--gold);
  stroke-width: 2;
  stroke-linejoin: round;
  stroke-linecap: round;
  vector-effect: non-scaling-stroke;
}
/* MunkeHub AI advisor card */
.ah-advisor {
  background: rgba(200, 164, 77, 0.06);
  border: 1px solid rgba(200, 164, 77, 0.35);
  border-radius: 8px;
  padding: 0.9rem 1rem;
  margin-bottom: 1rem;
}
.ah-adv-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.6rem;
}
.ah-adv-head h3 {
  margin: 0;
  font-family: Georgia, serif;
  font-size: 1rem;
  color: var(--gold-bright);
}
.ah-adv-summary {
  margin: 0.5rem 0 0.7rem;
  font-size: 0.88rem;
}
.ah-adv-cols {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 0.9rem;
}
.ah-adv-col h4 {
  margin: 0 0 0.35rem;
  font-size: 0.78rem;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--gold);
}
.ah-adv-col ul {
  margin: 0;
  padding-left: 1.1rem;
  font-size: 0.82rem;
}
.ah-adv-col li {
  margin-bottom: 0.3rem;
}
.ah-adv-mount {
  margin: 0.8rem 0 0;
  font-size: 0.85rem;
  color: var(--gold-bright);
}
.ah-adv-profs {
  margin: 0.35rem 0 0;
  font-size: 0.75rem;
  color: var(--muted);
}
.ah-warn {
  cursor: help;
  margin-left: 0.25rem;
}
/* watchlist star */
.star {
  background: none;
  border: none;
  color: var(--muted);
  cursor: pointer;
  font-size: 0.95rem;
  line-height: 1;
  padding: 0 0.15rem 0 0;
  flex: none;
}
.star:hover {
  color: var(--gold);
}
.star.on {
  color: var(--gold-bright);
}
/* 7-day sparkline */
.ah-sparkcell {
  width: 72px;
}
.spark {
  display: block;
  width: 60px;
  height: 18px;
  margin-left: auto;
}
.spark polyline {
  fill: none;
  stroke: var(--gold);
  stroke-width: 1.5;
  stroke-linejoin: round;
  stroke-linecap: round;
  vector-effect: non-scaling-stroke;
}
.ah-dealbadge {
  background: rgba(127, 209, 138, 0.15);
  border: 1px solid rgba(127, 209, 138, 0.5);
  border-radius: 4px;
  color: #7fd18a;
  font-size: 0.7rem;
  font-weight: 700;
  margin-left: 0.4rem;
  padding: 0.05rem 0.3rem;
}
.ah-credit a {
  color: var(--muted);
  text-decoration: underline;
}
.ah-credit a:hover {
  color: var(--gold-bright);
}
/* shopping list cards */
.shop-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(230px, 1fr));
  gap: 0.7rem;
}
.shop-card {
  background: #14131a;
  border: 1px solid var(--edge);
  border-radius: 8px;
  padding: 0.6rem 0.8rem;
}
.shop-range,
.tier-check span {
  display: inline-block;
  font-size: 0.72rem;
  font-weight: 700;
  color: var(--gold-bright);
  background: rgba(200, 164, 77, 0.12);
  border: 1px solid rgba(200, 164, 77, 0.4);
  border-radius: 4px;
  padding: 0.1rem 0.5rem;
}
.shop-card .shop-range {
  margin-bottom: 0.4rem;
}
/* tier header: checkbox range + tier total */
.shop-cardhead {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  flex-wrap: wrap;
  margin-bottom: 0.4rem;
}
.shop-cardhead .tier-check span {
  margin-bottom: 0;
}
.shop-total {
  font-size: 0.78rem;
  font-weight: 700;
  color: var(--gold-bright);
  white-space: nowrap;
}
.shop-miss {
  color: var(--muted);
  font-weight: 400;
  font-size: 0.7rem;
}
/* live price next to a reagent */
.shop-price {
  font-size: 0.72rem;
  color: var(--muted);
  margin-left: 0.4rem;
  white-space: nowrap;
}
/* skill banner: your level + remaining cost */
.skill-banner {
  display: flex;
  align-items: center;
  gap: 0.7rem;
  flex-wrap: wrap;
  background: rgba(127, 209, 138, 0.07);
  border: 1px solid rgba(127, 209, 138, 0.35);
  border-radius: 8px;
  padding: 0.55rem 0.9rem;
  margin-bottom: 0.8rem;
  font-size: 0.88rem;
}
.sb-label {
  color: var(--muted);
}
.sb-level {
  color: #7fd18a;
  font-family: Georgia, serif;
  font-size: 1.1rem;
}
.sb-bar {
  width: 140px;
}
.sb-cost {
  margin-left: auto;
  color: var(--gold-bright);
  font-weight: 700;
}
/* buy list cart */
.cart-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.6rem;
  margin-bottom: 0.5rem;
  font-size: 0.9rem;
}
.shop-have-cell {
  color: #7fd18a;
  font-weight: 700;
}
.link-btn {
  background: none;
  border: none;
  cursor: pointer;
  font-size: 0.78rem;
  padding: 0 0.15rem;
  opacity: 0.6;
  vertical-align: middle;
}
.link-btn:hover {
  opacity: 1;
}
/* "✓ have" — already in our bags */
.shop-have {
  font-size: 0.68rem;
  font-weight: 700;
  color: #7fd18a;
  background: rgba(127, 209, 138, 0.12);
  border: 1px solid rgba(127, 209, 138, 0.4);
  border-radius: 4px;
  padding: 0 0.35rem;
  margin-left: 0.35rem;
  white-space: nowrap;
}
.shop-list {
  list-style: none;
  margin: 0;
  padding: 0;
  font-size: 0.82rem;
}
.shop-list li {
  padding: 0.15rem 0;
}
.shop-list b {
  color: var(--gold-bright);
  font-weight: 700;
}
.shop-list a {
  color: var(--ink);
}
.shop-list a:hover {
  color: var(--gold-bright);
}
/* recipe list (Guides tab) */
.recipe-bar {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  align-items: center;
  margin-bottom: 0.6rem;
}
.recipe-search {
  flex: 1 1 240px;
  min-width: 180px;
  padding: 0.4rem 0.6rem;
  font-size: 0.85rem;
  color: var(--ink);
  background: rgba(255, 255, 255, 0.05);
  border: 1px solid rgba(255, 255, 255, 0.15);
  border-radius: 6px;
}
.recipe-search:focus {
  outline: none;
  border-color: var(--gold-bright);
}
.recipe-filters {
  display: flex;
  gap: 0.35rem;
}
.recipe-filters .chip.active {
  background: var(--gold-bright);
  color: #1a1410;
  border-color: var(--gold-bright);
}
.recipe-table td {
  vertical-align: top;
}
.recipe-state {
  display: inline-block;
  width: 1.1em;
  font-weight: 700;
}
.recipe-known .recipe-state {
  color: #7fd18a;
}
.recipe-table tr:not(.recipe-known) .recipe-state {
  color: #d08a8a;
}
.recipe-table tr:not(.recipe-known) td:first-child a {
  opacity: 0.9;
}
.recipe-src {
  font-size: 0.72rem;
  font-weight: 700;
  color: var(--gold-bright);
  text-transform: uppercase;
  letter-spacing: 0.03em;
}
.recipe-where {
  font-size: 0.8rem;
  color: var(--ink);
}
.recipe-teach {
  font-size: 0.75rem;
  opacity: 0.75;
}
/* leveling steps */
.step {
  margin-bottom: 0.9rem;
}
.step-head {
  display: inline-block;
  font-size: 0.8rem;
  font-weight: 700;
  color: #ffe2a6;
  background: rgba(247, 226, 173, 0.1);
  border: 1px solid rgba(247, 226, 173, 0.35);
  border-radius: 4px;
  padding: 0.15rem 0.7rem;
  margin-bottom: 0.4rem;
}
.step-note {
  margin: 0 0 0.5rem;
  font-size: 0.83rem;
  color: var(--muted);
}
.guide-notes {
  margin: 0;
  padding-left: 1.2rem;
  font-size: 0.85rem;
}
.guide-notes li {
  margin-bottom: 0.3rem;
}
.guide-notes a {
  color: var(--ink);
}
.guide-notes a:hover {
  color: var(--gold-bright);
}
/* trainer columns */
.trainer-cols {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 1rem;
}
.trainer-h5 {
  margin: 0.7rem 0 0.35rem;
  font-size: 0.8rem;
  text-transform: uppercase;
  letter-spacing: 0.03em;
  color: var(--muted);
}
.trainer-cols .trainer-h5:first-child {
  margin-top: 0;
}
/* generic trainer sections (new guide shape) */
.trainer-sec {
  margin-bottom: 0.9rem;
}
.trainer-sec .trainer-h5 {
  margin-top: 0;
}
.trainer-lines {
  margin: 0.2rem 0 0.4rem;
  padding-left: 1.2rem;
  font-size: 0.85rem;
}
.trainer-lines li {
  margin-bottom: 0.2rem;
}

/* rank badge: bottom-right, overlapping the icon */
.tal .rk {
  position: absolute;
  left: 22px;
  top: 34px;
  right: -7px;
  bottom: -7px;
  font-size: 10px;
  font-weight: 700;
  line-height: 10px;
  padding: 2px 4px;
  background: #06141d;
  color: #ffe2a6;
  border: 1px solid #6f4f27;
  border-radius: 3px;
  white-space: nowrap;
}

/* square icon slots with quality border + ilvl badge (armory look) */
.gear-slot {
  position: relative;
  width: 46px;
  height: 46px;
  background: #0e0d11;
  border: 2px solid #6b7480;
  border-radius: 4px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex: none;
}
.gear-slot.empty {
  opacity: 0.35;
}
.gear-slot.q1 { border-color: #9d9d9d; }
.gear-slot.q2 { border-color: #1eff00; }
.gear-slot.q3 { border-color: #0070dd; }
.gear-slot.q4 { border-color: #a335ee; }
.gear-slot.q5 { border-color: #ff8000; }
.gear-icon {
  width: 38px;
  height: 38px;
  border-radius: 2px;
  image-rendering: auto;
}
.gear-badge {
  position: absolute;
  right: 1px;
  bottom: 0;
  font-size: 0.62rem;
  font-weight: 700;
  color: #fff;
  background: rgba(0, 0, 0, 0.75);
  padding: 0 3px;
  border-radius: 3px 0 0 0;
  line-height: 1.3;
}
.gear-slot.q4 { border-left-color: #ff8000; }  /* epic */
.gear-slot.q3 { border-left-color: #a335ee; }  /* rare */
.gear-slot.q2 { border-left-color: #1eff00; }  /* uncommon */
.gear-slot-name {
  font-size: 0.65rem;
  text-transform: uppercase;
  color: var(--muted);
}
.gear-item {
  font-size: 0.8rem;
  color: var(--ink);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.gear-ilvl {
  font-size: 0.7rem;
  color: var(--gold-bright);
}
.char-name {
  font-weight: 700;
  font-size: 1rem;
}
.realm {
  display: block;
  color: var(--muted);
  font-size: 0.75rem;
  font-weight: 400;
}
.lvl {
  color: var(--gold-bright);
  font-weight: 600;
}
.owner {
  color: var(--muted);
}
.when {
  color: var(--muted);
  font-size: 0.8rem;
}

/* level progress bar (to 60) */
.lvl-bar {
  height: 5px;
  width: 56px;
  background: #14131a;
  border: 1px solid var(--edge);
  border-radius: 999px;
  overflow: hidden;
  margin-top: 0.2rem;
}
.lvl-fill { height: 100%; background: var(--gold); }

/* iLvl medals, stale sync warning, profession chips */
.medal { margin-right: 0.25rem; }
.stale { color: #e0a34a; }
.profs-cell { min-width: 150px; }
.prof-chip {
  display: inline-block;
  background: #14131a;
  border: 1px solid var(--edge);
  border-radius: 999px;
  padding: 0.08rem 0.5rem;
  font-size: 0.72rem;
  margin: 0.1rem 0.25rem 0.1rem 0;
  color: var(--muted);
  white-space: nowrap;
}
.dash-sub { font-size: 0.72rem; color: var(--muted); }
.dash-num.is-online { color: #7fd18a; }

/* avatar ring glows green while the character is in game */
.avatar.online {
  box-shadow: 0 0 0 2px rgba(127, 209, 138, 0.65), 0 2px 6px rgba(0, 0, 0, 0.45);
}

/* class colours (via .c-<class> on name + class cells) */
.c-warrior { color: #c79c6e; }
.c-paladin { color: #f58cba; }
.c-hunter { color: #aad372; }
.c-rogue { color: #fff569; }
.c-priest { color: #ffffff; }
.c-deathknight { color: #c41e3a; }
.c-shaman { color: #0070de; }
.c-mage { color: #69ccf0; }
.c-warlock { color: #9482c9; }
.c-monk { color: #00ff98; }
.c-druid { color: #ff7d0a; }
.c-demonhunter { color: #a330c9; }
.c-evoker { color: #33937f; }

/* ---------------- notices ---------------- */
.notice {
  background: var(--stone-light);
  border: 1px solid var(--edge);
  border-left: 3px solid var(--gold);
  border-radius: 6px;
  padding: 0.9rem 1.1rem;
  margin: 0.8rem 0;
}
.notice-head {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  gap: 1rem;
}
.notice h3 {
  margin: 0;
  color: var(--gold-bright);
  font-size: 1.02rem;
}
.notice time {
  color: var(--muted);
  font-size: 0.78rem;
  white-space: nowrap;
}
.notice p {
  margin: 0.5rem 0 0;
  line-height: 1.5;
}

/* ---------------- post form ---------------- */
.post-box {
  margin-top: 1.5rem;
  background: var(--stone-light);
  border: 1px dashed var(--edge);
  border-radius: 8px;
  padding: 0.75rem 1rem;
}
.post-box summary {
  cursor: pointer;
  color: var(--muted);
  font-size: 0.9rem;
}
.post-box form {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  margin-top: 0.75rem;
}
.post-box input,
.post-box textarea {
  background: #131217;
  border: 1px solid var(--edge);
  border-radius: 6px;
  color: var(--ink);
  padding: 0.55rem 0.7rem;
  font: inherit;
}
.post-box input:focus,
.post-box textarea:focus {
  outline: none;
  border-color: var(--gold);
}
.post-row {
  display: flex;
  gap: 0.5rem;
}
.post-row input {
  flex: 1;
}
.post-box button {
  background: linear-gradient(180deg, #d9b45c, #a8842f);
  border: 1px solid var(--gold);
  border-radius: 6px;
  color: #1a1508;
  font-weight: 700;
  padding: 0.5rem 1.4rem;
  cursor: pointer;
}
.post-box button:hover {
  filter: brightness(1.1);
}
.post-box button:disabled {
  opacity: 0.6;
  cursor: default;
}

/* ---------------- Roleplay ---------------- */
.rp-form {
  flex-direction: column;
  align-items: stretch;
}
.rp-form input,
.rp-form select,
.rp-form textarea {
  width: 100%;
  flex: none;
  min-width: 0;
}
.rp-form select {
  background: #14131a;
  border: 1px solid var(--edge);
  border-radius: 6px;
  color: var(--ink);
  font: inherit;
  font-size: 0.85rem;
  padding: 0.35rem 0.7rem;
}
.rp-form textarea {
  background: #14131a;
  border: 1px solid var(--edge);
  border-radius: 6px;
  color: var(--ink);
  font: inherit;
  font-size: 0.85rem;
  padding: 0.45rem 0.7rem;
  resize: vertical;
}
.rp-form textarea:focus,
.rp-form select:focus {
  outline: none;
  border-color: var(--gold);
}
.rp-cancel {
  background: #14131a !important;
  border: 1px solid var(--edge) !important;
  color: var(--muted) !important;
}
.rp-field {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}
.rp-form .ai-btn {
  align-self: flex-end;
  background: transparent;
  border: 1px dashed var(--gold);
  border-radius: 6px;
  color: var(--gold-bright);
  font-size: 0.72rem;
  font-weight: 700;
  letter-spacing: 0.03em;
  padding: 0.15rem 0.65rem;
  cursor: pointer;
  transition: all 0.12s;
}
.rp-form .ai-btn:hover {
  background: rgba(200, 164, 77, 0.14);
  filter: none;
}
.rp-form .ai-btn:disabled {
  opacity: 0.55;
  cursor: default;
}
.rp-draft-row {
  display: flex;
  align-items: center;
  gap: 0.7rem;
}
.rp-form .ai-btn.big {
  align-self: flex-start;
  font-size: 0.85rem;
  padding: 0.45rem 1.1rem;
  border-style: solid;
}
/* AI draft preview — parchment-style card before anything is saved */
.rp-preview {
  background: #191712;
  border: 1px solid var(--gold);
  border-radius: 8px;
  padding: 0.85rem 1rem;
}
.rp-preview-head {
  display: flex;
  align-items: baseline;
  gap: 0.7rem;
  flex-wrap: wrap;
  margin-bottom: 0.5rem;
}
.rp-preview-head b {
  color: var(--gold-bright);
}
.rp-preview-field {
  margin-top: 0.55rem;
}
.rp-preview-field label {
  display: block;
  font-size: 0.7rem;
  font-weight: 700;
  letter-spacing: 0.05em;
  text-transform: uppercase;
  color: var(--gold-bright);
  opacity: 0.85;
}
.rp-preview-field p {
  margin: 0.15rem 0 0;
  font-size: 0.88rem;
  line-height: 1.55;
}
.rp-preview-actions {
  display: flex;
  gap: 0.6rem;
  margin-top: 0.85rem;
}
.rp-preview-actions button {
  background: linear-gradient(180deg, #d9b45c, #a8842f);
  border: 1px solid var(--gold);
  border-radius: 6px;
  color: #1a1508;
  font-weight: 700;
  font-size: 0.82rem;
  padding: 0.4rem 1rem;
  cursor: pointer;
}
.rp-card {
  background: var(--stone-light);
  border: 1px solid var(--edge);
  border-radius: 8px;
  padding: 0.75rem 0.95rem;
  margin-bottom: 0.6rem;
}
.rp-head {
  display: flex;
  align-items: baseline;
  gap: 0.6rem;
  flex-wrap: wrap;
}
.rp-head b {
  font-size: 1.02rem;
}
.rp-tools {
  margin-left: auto;
  display: flex;
  gap: 0.3rem;
}
.rp-summary {
  color: var(--muted);
  font-size: 0.88rem;
  margin: 0.4rem 0 0;
}
.rp-text {
  white-space: pre-wrap;
  font-size: 0.9rem;
  line-height: 1.6;
  margin: 0.55rem 0 0;
}
.rp-fields {
  margin-top: 0.45rem;
}
.rp-fields summary {
  cursor: pointer;
  color: var(--gold-bright);
  font-size: 0.82rem;
}
.rp-fields .rp-text {
  margin-top: 0.4rem;
}
.rp-cat {
  background: rgba(200, 164, 77, 0.12);
  border: 1px solid var(--edge);
  border-radius: 999px;
  color: var(--gold-bright);
  font-size: 0.7rem;
  font-weight: 700;
  padding: 0.1rem 0.55rem;
  text-transform: uppercase;
  letter-spacing: 0.04em;
}

/* ---------------- AI RP coach ---------------- */
.coach-wrap {
  display: flex;
  flex-direction: column;
  gap: 0.8rem;
}
.coach-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 1rem;
  flex-wrap: wrap;
}
.coach-head b {
  font-size: 1.02rem;
}
.coach-head p {
  margin: 0.25rem 0 0;
  max-width: 60ch;
}
.coach-log {
  background: #14131a;
  border: 1px solid var(--edge);
  border-radius: 8px;
  padding: 0.5rem 0.75rem;
}
.coach-log summary {
  cursor: pointer;
  color: var(--gold-bright);
  font-size: 0.82rem;
}
.coach-lines {
  margin-top: 0.5rem;
  max-height: 220px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 0.2rem;
}
.coach-line {
  font-size: 0.8rem;
  line-height: 1.45;
  display: flex;
  gap: 0.45rem;
  align-items: baseline;
}
.coach-ch {
  flex: none;
  min-width: 4.2rem;
  color: var(--muted);
  font-size: 0.68rem;
  text-transform: uppercase;
  letter-spacing: 0.04em;
}
.coach-line b {
  flex: none;
  color: var(--gold-bright);
  font-weight: 600;
}
.coach-form {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}
.coach-form textarea {
  background: #14131a;
  border: 1px solid var(--edge);
  border-radius: 6px;
  color: var(--ink);
  font: inherit;
  font-size: 0.88rem;
  padding: 0.5rem 0.75rem;
  resize: vertical;
}
.coach-form textarea:focus {
  outline: none;
  border-color: var(--gold);
}
.coach-form button {
  align-self: flex-start;
  background: linear-gradient(180deg, #d9b45c, #a8842f);
  border: 1px solid var(--gold);
  border-radius: 6px;
  color: #1a1508;
  font-weight: 700;
  font-size: 0.85rem;
  padding: 0.45rem 1.2rem;
  cursor: pointer;
}
.coach-form button:disabled {
  opacity: 0.55;
  cursor: default;
}
.coach-result {
  background: #191712;
  border: 1px solid var(--gold);
  border-radius: 8px;
  padding: 0.85rem 1rem;
  display: flex;
  flex-direction: column;
  gap: 0.7rem;
}
.coach-reply {
  margin: 0;
  font-size: 0.9rem;
  line-height: 1.6;
}
.coach-sugg {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
}
.coach-sugg p {
  margin: 0;
}
.coach-sugg-line {
  display: flex;
  align-items: flex-start;
  gap: 0.5rem;
  background: #14131a;
  border: 1px solid var(--edge);
  border-radius: 6px;
  padding: 0.45rem 0.65rem;
  font-size: 0.88rem;
  line-height: 1.5;
}
.coach-sugg-line span {
  flex: 1;
  white-space: pre-wrap;
}
.coach-tip {
  margin: 0;
  font-size: 0.82rem;
  color: var(--muted);
  border-top: 1px solid var(--edge);
  padding-top: 0.6rem;
}

/* ---------------- MunkeAI floating chat ---------------- */
/* Floating action button, bottom-right, above the footer. */
.ai-fab {
  position: fixed;
  right: 1.4rem;
  bottom: 1.4rem;
  z-index: 900;
  width: 3.4rem;
  height: 3.4rem;
  border-radius: 50%;
  border: 1px solid var(--gold);
  background: linear-gradient(180deg, #d9b45c, #a8842f);
  color: #1a1508;
  font-size: 1.5rem;
  line-height: 1;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 6px 20px rgba(0, 0, 0, 0.55);
  transition: transform 0.15s ease, box-shadow 0.15s ease;
}
.ai-fab:hover {
  transform: translateY(-2px);
  box-shadow: 0 9px 26px rgba(0, 0, 0, 0.65);
}
.ai-fab.open {
  background: #1c1a22;
  color: var(--gold-bright);
}
.ai-fab-ico {
  pointer-events: none;
}
.ai-fab-badge {
  position: absolute;
  top: -0.2rem;
  right: -0.2rem;
  min-width: 1.3rem;
  height: 1.3rem;
  padding: 0 0.3rem;
  border-radius: 999px;
  background: #ff6b6b;
  color: #fff;
  font-size: 0.72rem;
  font-weight: 700;
  display: flex;
  align-items: center;
  justify-content: center;
  border: 2px solid #14131a;
}

/* The chat window itself. */
.ai-window {
  position: fixed;
  right: 1.4rem;
  bottom: 1.4rem;
  z-index: 901;
  width: min(28rem, calc(100vw - 2rem));
  height: min(38rem, calc(100vh - 2.8rem));
  display: flex;
  flex-direction: column;
  gap: 0.55rem;
  background: #191712;
  border: 1px solid var(--gold);
  border-radius: 12px;
  padding: 0.85rem;
  box-shadow: 0 14px 44px rgba(0, 0, 0, 0.7);
}
.ai-win-head {
  display: flex;
  align-items: baseline;
  gap: 0.5rem;
  flex-wrap: wrap;
  border-bottom: 1px solid var(--edge);
  padding-bottom: 0.5rem;
}
.ai-win-title {
  font-weight: 700;
  font-size: 0.95rem;
  color: var(--gold-bright);
}
.ai-win-sub {
  font-size: 0.72rem;
  color: var(--muted);
}
.ai-win-tools {
  margin-left: auto;
  display: flex;
  gap: 0.25rem;
}
.ai-win-btn {
  background: transparent;
  border: 1px solid var(--edge);
  border-radius: 6px;
  color: var(--muted);
  width: 1.6rem;
  height: 1.6rem;
  line-height: 1;
  cursor: pointer;
  font-size: 0.85rem;
}
.ai-win-btn:hover {
  border-color: var(--gold);
  color: var(--gold-bright);
}
.ai-win-close:hover {
  border-color: #ff6b6b;
  color: #ff6b6b;
}
.ai-win-err {
  margin: 0;
  font-size: 0.8rem;
}
.ai-win-foot {
  display: flex;
  align-items: center;
  min-height: 1.2rem;
}
.ai-win-hint {
  font-size: 0.72rem;
}
.ai-thread {
  background: #14131a;
  border: 1px solid var(--edge);
  border-radius: 8px;
  padding: 0.8rem;
  min-height: 10rem;
  flex: 1;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 0.65rem;
}
.ai-empty {
  margin: auto 0;
  text-align: center;
}
.ai-suggest {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem;
  justify-content: center;
  margin-top: 0.5rem;
}
.ai-msg {
  display: flex;
  flex-direction: column;
  gap: 0.2rem;
  max-width: 92%;
}
.ai-user {
  align-self: flex-end;
  align-items: flex-end;
}
.ai-assistant {
  align-self: flex-start;
}
.ai-who {
  font-size: 0.66rem;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--muted);
}
.ai-bubble {
  background: #1c1a22;
  border: 1px solid var(--edge);
  border-radius: 10px;
  padding: 0.5rem 0.7rem;
  font-size: 0.86rem;
  line-height: 1.55;
  word-break: break-word;
}
.ai-bubble p {
  margin: 0 0 0.45rem;
}
.ai-bubble p:last-child {
  margin-bottom: 0;
}
.ai-bubble ul {
  margin: 0.2rem 0 0.5rem;
  padding-left: 1.2rem;
}
.ai-bubble li {
  margin: 0.15rem 0;
}
.ai-bubble code {
  background: #0f0e13;
  border: 1px solid var(--edge);
  border-radius: 4px;
  padding: 0.05rem 0.3rem;
  font-size: 0.85em;
}
.ai-bubble b {
  color: var(--gold-bright);
}
.ai-user .ai-bubble {
  background: #2a2416;
  border-color: var(--gold);
  color: #f3e6c4;
}
.ai-thinking {
  color: var(--muted);
  font-style: italic;
}
.ai-toggle {
  display: flex;
  align-items: center;
  gap: 0.4rem;
  font-size: 0.76rem;
  color: var(--muted);
  cursor: pointer;
}
.ai-toggle input {
  accent-color: var(--gold);
}
.ai-toggle b {
  color: var(--gold-bright);
}
.ai-form {
  display: flex;
  gap: 0.4rem;
  align-items: flex-end;
}
.ai-input-wrap {
  position: relative;
  flex: 1;
  display: flex;
}
.ai-suggest-list {
  position: absolute;
  left: 0;
  right: 0;
  bottom: calc(100% + 0.3rem);
  margin: 0;
  padding: 0.25rem;
  list-style: none;
  background: #1c1a22;
  border: 1px solid var(--gold);
  border-radius: 8px;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.6);
  max-height: 13rem;
  overflow-y: auto;
  z-index: 5;
}
.ai-suggest-item {
  display: flex;
  align-items: baseline;
  gap: 0.4rem;
  padding: 0.3rem 0.45rem;
  border-radius: 5px;
  cursor: pointer;
  font-size: 0.82rem;
}
.ai-suggest-item:hover,
.ai-suggest-item.active {
  background: rgba(200, 164, 77, 0.16);
}
.ai-sg-ico {
  flex: none;
  font-size: 0.75rem;
}
.ai-sg-name {
  color: var(--ink);
  font-weight: 600;
}
.ai-sg-sub {
  margin-left: auto;
  flex: none;
  font-size: 0.68rem;
  color: var(--muted);
  text-transform: uppercase;
  letter-spacing: 0.03em;
}
.ai-form textarea {
  flex: 1;
  background: #14131a;
  border: 1px solid var(--edge);
  border-radius: 6px;
  color: var(--ink);
  font: inherit;
  font-size: 0.85rem;
  padding: 0.45rem 0.65rem;
  resize: none;
  max-height: 6rem;
}
.ai-form textarea:focus {
  outline: none;
  border-color: var(--gold);
}
.ai-form button {
  background: linear-gradient(180deg, #d9b45c, #a8842f);
  border: 1px solid var(--gold);
  border-radius: 6px;
  color: #1a1508;
  font-weight: 700;
  font-size: 0.8rem;
  padding: 0.5rem 0.9rem;
  cursor: pointer;
}
.ai-form button:disabled {
  opacity: 0.55;
  cursor: default;
}

/* ---------------- misc ---------------- */
.muted { color: var(--muted); }
.error { color: #ff6b6b; }
.ok { color: #7ec97e; }
footer {
  margin-top: 2.5rem;
  font-size: 0.78rem;
  color: var(--muted);
  text-align: center;
  opacity: 0.8;
}

/* ---------------- mobile ---------------- */
@media (max-width: 640px) {
  .banner-inner { padding: 1rem; flex-wrap: wrap; }
  .titles h1 { font-size: 1.5rem; }
  .crest { font-size: 2rem; }
  .crest-char { width: 2.4rem; height: 2.4rem; font-size: 1.2rem; }
  .crest-char .crest-glyph svg { width: 1.3rem; height: 1.3rem; }
  /* identity picker drops to its own line on phones */
  .whoami { order: 10; width: 100%; }
  .whoami-select { flex: 1; max-width: none; }

  /* MunkeAI: full-width sheet on phones, FAB tucked in tighter */
  .ai-fab { right: 0.9rem; bottom: 0.9rem; width: 3rem; height: 3rem; font-size: 1.3rem; }
  .ai-window {
    right: 0.5rem;
    left: 0.5rem;
    bottom: 0.5rem;
    width: auto;
    height: calc(100vh - 1rem);
  }

  /* table → stacked cards */
  .roster thead { display: none; }
  .roster, .roster tbody, .roster tr, .roster td { display: block; width: 100%; }
  .roster tr {
    border: 1px solid var(--edge);
    border-radius: 8px;
    margin-bottom: 0.6rem;
    padding: 0.4rem 0.6rem;
  }
  .roster td {
    border: none;
    padding: 0.25rem 0;
    display: flex;
    justify-content: space-between;
  }
  .roster td::before {
    content: attr(data-label);
    color: var(--muted);
    font-size: 0.75rem;
    text-transform: uppercase;
  }
  .realm { display: inline; margin-left: 0.4rem; }
  .avatar { width: 28px; height: 28px; }
  .avatar svg { width: 18px; height: 18px; }
  .avatar img { padding: 2px; }

  /* paper doll stacks: render first, then slot columns */
  .paperdoll { grid-template-columns: 1fr; }
  .pd-center { order: -1; min-width: 0; min-height: 0; }
  .pd-render { max-height: 260px; }
  .pd-mv { width: 100%; height: 260px; }
  .pd-avatar { width: 72px; height: 72px; }
  .pd-bottom { justify-content: flex-start; flex-wrap: wrap; }
  .ah-name { font-size: 1.2rem; }
  .ah-stat b { font-size: 1.5rem; }

  /* detail row spans full width, no fake label */
  .detail-row td { display: block; }
  .detail-row td::before { display: none; }
  .dash { grid-template-columns: repeat(2, 1fr); }
  .roster-tools { gap: 0.4rem; }
  .rt-count { margin-left: 0; width: 100%; }
  .classchart { grid-template-columns: 1fr; }
  .lvl-bar { width: 44px; }

  /* guides: rail becomes a horizontal scroll strip above the content */
  .guides-layout { grid-template-columns: 1fr; gap: 0.9rem; }
  .guides-rail {
    position: static;
    flex-direction: row;
    overflow-x: auto;
    padding-bottom: 0.3rem;
    gap: 0.35rem;
  }
  .rail-item { width: auto; flex: none; }
  .guide-progress { display: none; }
}

/* ================= PvP tab ================= */
.pvp-me {
  margin: 1rem 0;
  padding: 0.9rem 1rem;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: rgba(255, 255, 255, 0.02);
}
.pvp-me-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem 1.4rem;
  margin: 0.5rem 0;
  font-size: 0.92rem;
}
.pvp-me-grid b { color: var(--gold-bright); }
.pvp-me-cols {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 1rem;
  margin-top: 0.6rem;
}
.pvp-mini-title {
  display: block;
  font-size: 0.78rem;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--muted);
  margin-bottom: 0.35rem;
}
.pvp-chip {
  display: inline-block;
  padding: 0.12rem 0.5rem;
  margin: 0 0.3rem 0.3rem 0;
  border-radius: 999px;
  font-size: 0.8rem;
  border: 1px solid var(--line);
}
.pvp-chip.good { color: #7ee787; border-color: rgba(126, 231, 135, 0.4); }
.pvp-chip.bad { color: #ff7b72; border-color: rgba(255, 123, 114, 0.4); }
.pvp-two {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 1rem;
}
.pvp-list { list-style: none; padding: 0; margin: 0.4rem 0 0; max-width: 320px; }
.pvp-list li {
  display: flex;
  justify-content: space-between;
  gap: 1rem;
  padding: 0.3rem 0;
  border-bottom: 1px solid var(--line);
  font-size: 0.9rem;
}
.pvp-list li b { color: var(--gold-bright); }
.pvp-feed { list-style: none; padding: 0; margin: 0.4rem 0 0; }
.pvp-feed li {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  padding: 0.4rem 0.2rem;
  border-bottom: 1px solid var(--line);
  font-size: 0.9rem;
}
.pvp-feed li.death { background: rgba(255, 123, 114, 0.06); }
.pvp-feed-icon { flex: none; }
.pvp-feed-text { flex: 1; }
.pvp-feed-text b { color: var(--gold-bright); }
.pvp-feed li.death .pvp-feed-text b:last-child { color: #ff7b72; }
.pvp-feed-zone { font-size: 0.8rem; }
.pvp-feed-when { font-size: 0.78rem; white-space: nowrap; }
.pvp-win { color: #7ee787; font-weight: 600; }
.pvp-loss { color: #ff7b72; font-weight: 600; }
.pvp-zones { margin-top: 0.5rem; }
.pvp-zone {
  display: grid;
  grid-template-columns: 160px 1fr 70px;
  align-items: center;
  gap: 0.7rem;
  padding: 0.3rem 0;
  font-size: 0.88rem;
}
.pvp-zone-name { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.pvp-zone-bars { display: flex; flex-direction: column; gap: 2px; }
.pvp-zone-bar { height: 7px; border-radius: 3px; min-width: 2px; }
.pvp-zone-bar.good { background: #7ee787; }
.pvp-zone-bar.bad { background: #ff7b72; }
.pvp-zone-nums { text-align: right; white-space: nowrap; }
.pvp-ready { margin-top: 0.5rem; }
.pvp-ready-row {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 0.5rem;
  padding: 0.45rem 0;
  border-bottom: 1px solid var(--line);
}
.pvp-ready-name { font-weight: 600; min-width: 180px; }
.pvp-ready-issues { flex: 1; }
@media (max-width: 720px) {
  .pvp-me-cols, .pvp-two { grid-template-columns: 1fr; }
  .pvp-zone { grid-template-columns: 110px 1fr 60px; }
}
</style>