// @ts-check

const repository = 'https://github.com/nicola-ferrarese/PPL-exam-prep';

/** @type {import('@docusaurus/types').Config} */
export default {
  title: 'PPL exam preparation',
  tagline: 'A study app for the PPL theory exam, written in Go',
  favicon: 'img/icon.svg',
  url: process.env.DOCS_URL ?? 'http://localhost:8090',
  baseUrl: '/',
  trailingSlash: true, // any static file server can then serve the pages

  // Broken links fail the build.
  onBrokenLinks: 'throw',
  onBrokenAnchors: 'throw',
  markdown: {
    format: 'detect', // .md files are plain Markdown, as on GitHub
    mermaid: true,
    hooks: {onBrokenMarkdownLinks: 'throw', onBrokenMarkdownImages: 'throw'},
  },
  themes: ['@docusaurus/theme-mermaid'],

  presets: [
    [
      'classic',
      /** @type {import('@docusaurus/preset-classic').Options} */
      ({
        docs: {
          path: '../docs', // outside this folder, so they are easy to find
          routeBasePath: '/',
          sidebarPath: './sidebars.js',
          editUrl: ({docPath}) => `${repository}/blob/main/docs/${docPath}`,
        },
        blog: false,
        pages: false,
        theme: {customCss: './src/css/custom.css'},
      }),
    ],
  ],

  themeConfig:
    /** @type {import('@docusaurus/preset-classic').ThemeConfig} */
    ({
      colorMode: {respectPrefersColorScheme: true},
      mermaid: {options: {class: {hideEmptyMembersBox: true}}},
      navbar: {
        title: 'PPL exam preparation',
        logo: {alt: '', src: 'img/icon.svg'},
        items: [
          {type: 'docSidebar', sidebarId: 'guides', label: 'Guides', position: 'left'},
          {type: 'docSidebar', sidebarId: 'architecture', label: 'Architecture', position: 'left'},
          {type: 'docSidebar', sidebarId: 'learning', label: 'Learning Go', position: 'left'},
          {href: repository, label: 'GitHub', position: 'right'},
        ],
      },
    }),
};
