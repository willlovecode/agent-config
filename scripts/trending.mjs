// Collects a long list of fast-growing GitHub repos, because github.com/trending
// shows only ~14 repos per view and has no second page (page=2 returns page 1).
// Two sources, both official:
//   1. trending pages: day/week/month x language slices (each slice is a different 14)
//   2. Search API through `gh` (needs `gh auth login`): newest repos by stars, paged to --top
// Usage: node scripts/trending.mjs [--days 30] [--top 100] [--topic agent-skills] [--out file.md]
import { execFileSync } from 'node:child_process';
import { writeFileSync } from 'node:fs';

const arg = (k, d) => { const i = process.argv.indexOf('--' + k); return i > 0 ? process.argv[i + 1] : d; };
const days = Number(arg('days', 30));
const top = Math.min(Number(arg('top', 100)), 1000);
const topic = arg('topic', '');
const out = arg('out', '');
const UA = 'agent-config-research/1.0';
const LANGS = ['', 'python', 'typescript', 'javascript', 'go', 'rust', 'java', 'shell', 'powershell', 'jupyter-notebook'];
const sleep = ms => new Promise(r => setTimeout(r, ms));
const clean = s => (s || '').replace(/<[^>]+>/g, '').replace(/&amp;/g, '&').replace(/&#39;|&#x27;/g, "'").replace(/\s+/g, ' ').trim();

const repos = new Map();
const add = (name, patch) => repos.set(name, { name, tags: [], ...repos.get(name), ...patch });
const tag = (name, t) => { const e = repos.get(name); e.tags = [...new Set([...e.tags, t])]; };

for (const since of ['daily', 'weekly', 'monthly']) {
  for (const lang of LANGS) {
    const res = await fetch(`https://github.com/trending${lang ? '/' + lang : ''}?since=${since}`, { headers: { 'User-Agent': UA } });
    if (!res.ok) { console.error(`trending ${since} ${lang || 'all'}: HTTP ${res.status}`); continue; }
    for (const row of (await res.text()).split('<article class="Box-row">').slice(1)) {
      const name = (row.match(/<h2[^>]*>[\s\S]*?href="\/([^"]+)"/) || [])[1];
      if (!name) continue;
      const gain = (row.match(/([\d,]+)\s+stars\s+(?:today|this week|this month)/) || [])[1] || '?';
      add(name, { desc: clean((row.match(/<p class="[^"]*col-9[^"]*">([\s\S]*?)<\/p>/) || [])[1]) });
      tag(name, `${since}${lang ? ':' + lang : ''} +${gain}`);
    }
    await sleep(400);
  }
}

const since = new Date(Date.now() - days * 864e5).toISOString().slice(0, 10);
const q = `created:>${since} stars:>100${topic ? ' topic:' + topic : ''}`;
for (let page = 1; page <= Math.ceil(top / 100); page++) {
  const json = JSON.parse(execFileSync('gh', ['api', '-X', 'GET', 'search/repositories',
    '-f', `q=${q}`, '-f', 'sort=stars', '-f', 'per_page=100', '-f', `page=${page}`], { encoding: 'utf8', maxBuffer: 1 << 26 }));
  for (const r of json.items) {
    add(r.full_name, { desc: r.description || '' });
    Object.assign(repos.get(r.full_name), { stars: r.stargazers_count, created: r.created_at.slice(0, 10), pushed: r.pushed_at.slice(0, 10), license: r.license?.spdx_id || '-' });
    tag(r.full_name, `new<${days}d`);
  }
  await sleep(1500);
}

const rows = [...repos.values()].sort((a, b) => (b.stars || 0) - (a.stars || 0));
const md = [`# GitHub: trending slices + top ${top} new repos (created since ${since}), ${rows.length} unique`, '',
  '| repo | stars | created | pushed | license | where | description |', '|---|---|---|---|---|---|---|',
  ...rows.map(r => `| ${r.name} | ${r.stars ?? ''} | ${r.created ?? ''} | ${r.pushed ?? ''} | ${r.license ?? ''} | ${r.tags.slice(0, 3).join(', ')} | ${(r.desc || '').slice(0, 110).replace(/\|/g, '/')} |`)].join('\n');
if (out) writeFileSync(out, md); else console.log(md);
console.error(`${rows.length} repos${out ? ' -> ' + out : ''}`);
