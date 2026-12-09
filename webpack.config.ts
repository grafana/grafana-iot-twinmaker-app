import { createRequire } from 'node:module';
import CopyWebpackPlugin from 'copy-webpack-plugin';
import type { Configuration } from 'webpack';
import { merge } from 'webpack-merge';
import WebpackShellPluginNext from 'webpack-shell-plugin-next';
import grafanaConfig from './.config/webpack/webpack.config.ts';

const require = createRequire(import.meta.url);

const config = async (env): Promise<Configuration> => {
  const baseConfig = await grafanaConfig(env);

  return merge(baseConfig, {
    module: {
      rules: [
        {
          test: /\.hdr$/,
          loader: 'file-loader',
          options: {
            name: '[name].[ext]',
            outputPath: 'static',
            publicPath: 'public/plugins/grafana-iot-twinmaker-app/static/',
          },
        },
      ],
    },
    resolve: {
      fallback: {
        util: false,
        crypto: false,
        path: require.resolve('path-browserify'),
      },
    },
    plugins: [
      new CopyWebpackPlugin({
        patterns: [
          {
            from: '../pkg/schema/dsconfig.json',
            to: './datasource/schema/dsconfig.json',
          },
          {
            from: '../pkg/schema/schema.gen.json',
            to: './datasource/schema/v0alpha1.json',
          },
          {
            from: '../pkg/schema/settings.gen.json',
            to: './datasource/schema/v0alpha1/settings.json',
          },
          {
            from: '../pkg/schema/settings.examples.gen.json',
            to: './datasource/schema/v0alpha1/settings.examples.json',
          },
        ],
      }),
      new WebpackShellPluginNext({
      onBuildEnd:{
        scripts: ['npx matterport-assets dist/static/matterport'],
        blocking: false,
        parallel: true
      }})
    ],
  });
};

export default config;
