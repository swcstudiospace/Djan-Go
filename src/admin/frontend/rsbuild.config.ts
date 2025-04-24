import { defineConfig } from '@rsbuild/core';
import { pluginReact } from '@rsbuild/plugin-react';
import { pluginTailwindCSS } from '@rsbuild/plugin-tailwind';

export default defineConfig({
  plugins: [
    pluginReact(),
    pluginTailwindCSS(),
  ],
  source: {
    alias: {
      '@': './src',
    },
  },
  server: {
    port: 3000,
  },
  output: {
    distPath: {
      root: 'dist',
      js: 'assets/js',
      css: 'assets/css',
      image: 'assets/images',
      font: 'assets/fonts',
    },
  },
  tools: {
    bundlerChain: (chain, { CHAIN_ID }) => {
      if (CHAIN_ID === 'build:js') {
        chain.output.publicPath('/static/admin/');
      }
    },
  },
});
