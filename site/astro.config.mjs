// @ts-check
import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';
import starlightLlmsTxt from 'starlight-llms-txt';

const site = process.env.PUBLIC_SITE_URL ?? 'https://ghchinoy.github.io';
const base = process.env.PUBLIC_BASE_PATH ?? '/eldamo-app';

export default defineConfig({
  site,
  base,
  output: 'static',
  integrations: [
    starlight({
      title: 'Mithlond Reader for Eldamo',
      description:
        'An offline-first desktop lexicon and optional AI research companion for J.R.R. Tolkien’s constructed languages.',
      favicon: '/favicon.svg',
      social: [
        {
          icon: 'open-book',
          label: 'Eldamo.org (Paul Strack)',
          href: 'https://eldamo.org/',
        },
        {
          icon: 'github',
          label: 'GitHub',
          href: 'https://github.com/ghchinoy/eldamo-app',
        },
      ],
      components: {
        Head: './src/components/Head.astro',
        Footer: './src/components/Footer.astro',
      },
      customCss: ['./src/styles/custom.css'],
      credits: false,
      editLink: {
        baseUrl: 'https://github.com/ghchinoy/eldamo-app/edit/main/site/',
      },
      sidebar: [
        {
          label: 'New Users',
          items: [
            { label: 'Download & Install', slug: 'getting-started/install' },
            { label: 'First Launch & Databases', slug: 'getting-started/first-launch' },
            { label: 'Searching & Browsing', slug: 'getting-started/searching' },
            { label: 'Tengwar Transliteration', slug: 'getting-started/tengwar' },
            { label: 'Reading Entries & Badges', slug: 'getting-started/reading-entries' },
          ],
        },
        {
          label: 'Tolkien Linguistics 101',
          items: [
            { label: 'Morphology & Inflections', slug: 'linguistics/morphology-compounds' },
            { label: 'Syllables, Weight & Stress', slug: 'linguistics/prosody-stress' },
            { label: 'Sound Laws, Cognates & Periods', slug: 'linguistics/sound-laws-cognates' },
          ],
        },
        {
          label: 'Advanced Users',
          items: [
            { label: 'Etymology & Source Concordance', slug: 'advanced/etymology-concordance' },
            { label: 'Optional AI & Lexicon Assistant', slug: 'advanced/optional-ai' },
            { label: 'Shortcuts, Themes & Diagnostics', slug: 'advanced/shortcuts-diagnostics' },
            { label: 'Offline Mode & Privacy Model', slug: 'advanced/offline-privacy' },
          ],
        },
        {
          label: 'Project & Developers',
          items: [
            { label: 'Building From Source & Docs', slug: 'project/developers' },
            { label: 'Credits, Dataset & License', slug: 'project/credits' },
          ],
        },
      ],
      plugins: [
        starlightLlmsTxt({
          details:
            'Mithlond Reader for Eldamo is an independent offline-first macOS, Windows, and Linux lexicon app for Tolkien’s languages with optional Gemini semantic search and Lexicon Grounded AI. Built on Paul Strack’s Eldamo lexicon (https://eldamo.org/), licensed under CC BY 4.0 (https://creativecommons.org/licenses/by/4.0/).',
        }),
      ],
    }),
  ],
});
