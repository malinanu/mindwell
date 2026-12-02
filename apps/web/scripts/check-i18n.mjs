import fs from 'node:fs';
import path from 'node:path';

const messagesDir = path.resolve(process.cwd(), 'messages');
const en = JSON.parse(fs.readFileSync(path.join(messagesDir, 'en.json'), 'utf8'));
const locales = ['si', 'ta'];

function flattenKeys(obj, prefix = '') {
  const keys = [];
  for (const [k, v] of Object.entries(obj)) {
    const full = prefix ? `${prefix}.${k}` : k;
    if (v && typeof v === 'object' && !Array.isArray(v)) {
      keys.push(...flattenKeys(v, full));
    } else {
      keys.push(full);
    }
  }
  return keys;
}

function pseudoLocalize(obj) {
  const out = {};
  for (const [k, v] of Object.entries(obj)) {
    if (v && typeof v === 'object' && !Array.isArray(v)) {
      out[k] = pseudoLocalize(v);
    } else {
      out[k] = `[!! ${String(v)} !!]`;
    }
  }
  return out;
}

const enKeys = new Set(flattenKeys(en));
let failed = false;

for (const loc of locales) {
  const target = JSON.parse(fs.readFileSync(path.join(messagesDir, `${loc}.json`), 'utf8'));
  const targetKeys = new Set(flattenKeys(target));
  const missing = [...enKeys].filter((k) => !targetKeys.has(k));
  if (missing.length > 0) {
    console.error(`Missing keys in ${loc}.json:\n  ${missing.join('\n  ')}`);
    failed = true;
  }
}

if (process.argv.includes('--pseudo')) {
  fs.writeFileSync(
    path.join(messagesDir, 'pseudo.json'),
    JSON.stringify(pseudoLocalize(en), null, 2) + '\n',
    'utf8',
  );
  console.log('Generated messages/pseudo.json');
}

if (failed) {
  process.exit(1);
}
console.log(`i18n check passed (${enKeys.size} keys verified across en, si, ta).`);
