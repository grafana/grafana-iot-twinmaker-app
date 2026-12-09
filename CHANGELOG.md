# Changelog

## Unreleased

- chore: add `dsconfig` configuration schema and generated artifacts for the nested AWS IoT TwinMaker datasource

## 3.0.1

- fix(deps): bump @grafana/aws-sdk to 0.13.1
- chore(deps): fix CVEs

## 3.0.0

- fix: *breaking change* restrict reads to resources tagged with the workspace ID
- fix: restrict property value writes to the alarm_threshold write shape

## 2.1.15

- fix: resolve security vulnerabilities by bumping dompurify, zod, and kin-openapi

## 2.1.14

- Bump backend dependency

## 2.1.13

- chore: update Go to 1.27.3

## 2.1.12

- fix: resolve security vulnerabilities in dompurify, moment, source-map-js, postcss-selector-parser, smol-toml, and golang.org/x/net

## 2.1.11

- fix: resolve security vulnerabilities (CVE-2026-102276, CVE-2026-102277, CVE-2026-102278) by bumping the brace-expansion override to 2.1.7
- chore: remove redundant npm overrides for @grafana/i18n, @remix-run/router, and @matterport/r3f (already pinned to the same versions by their dependents)

## 2.1.10

- fix: resolve security vulnerabilities (CVE-2026-45249)

## 2.1.9

- fix: resolve security vulnerabilities (CVE-2026-83608, CVE-2026-83613, CVE-2026-83614, CVE-2026-83615, CVE-2026-83616, CVE-2026-83619, CVE-2026-84375, CVE-2026-84445)

## 2.1.8

- fix: resolve CVEs in golang.org/x/crypto, golang.org/x/mod, google.golang.org/grpc, uuid, and fast-uri in [#816](https://github.com/grafana/grafana-iot-twinmaker-app/pull/816)

## 2.1.7

- fix: fixed out of SLO CVEs in [#810](https://github.com/grafana/grafana-iot-twinmaker-app/pull/810)
- chore(deps): bump dependencies in [#809](https://github.com/grafana/grafana-iot-twinmaker-app/pull/809)
- fix(deps): update dependency immutable to v5 [security] in [#806](https://github.com/grafana/grafana-iot-twinmaker-app/pull/806)
- ci: add reusable add-to-project workflow in [#798](https://github.com/grafana/grafana-iot-twinmaker-app/pull/798)
- ci: adopt shared reusable stale workflow in [#797](https://github.com/grafana/grafana-iot-twinmaker-app/pull/797)
- chore(deps): update backend dependencies (major) in [#799](https://github.com/grafana/grafana-iot-twinmaker-app/pull/799)
- chore(deps): update Go dependencies in [#808](https://github.com/grafana/grafana-iot-twinmaker-app/pull/808)
- chore: bump ci-cd-workflows version to support new way to publish docs in [#793](https://github.com/grafana/grafana-iot-twinmaker-app/pull/793)
- fix: resolve critical CVEs in [#803](https://github.com/grafana/grafana-iot-twinmaker-app/pull/803)
- chore: use shared data-sources Renovate base preset in [#789](https://github.com/grafana/grafana-iot-twinmaker-app/pull/789)
- fix: fix plugin failing to load on Grafana 13 (React 19) in [#802](https://github.com/grafana/grafana-iot-twinmaker-app/pull/802)
- chore: simplify CODEOWNERS to use a global owner in [#787](https://github.com/grafana/grafana-iot-twinmaker-app/pull/787)
- chore: make grafanaDependency prerelease-inclusive in [#786](https://github.com/grafana/grafana-iot-twinmaker-app/pull/786)
- chore: update plugin-ci-workflows to v8.0.1 in [#766](https://github.com/grafana/grafana-iot-twinmaker-app/pull/766)
- ci: use GATB in GitHub workflows in [#750](https://github.com/grafana/grafana-iot-twinmaker-app/pull/750)
- chore: disable install scripts in package manager configs in [#735](https://github.com/grafana/grafana-iot-twinmaker-app/pull/735)
- chore: set enable scripts to false in .yarnrc.yml in [#733](https://github.com/grafana/grafana-iot-twinmaker-app/pull/733)
- chore(deps): update grafana/plugin-ci-workflows/ci-cd-workflows action to v7.3.1 in [#700](https://github.com/grafana/grafana-iot-twinmaker-app/pull/700)
- chore(deps): update module go.opentelemetry.io/otel to v1.41.0 [security] in [#724](https://github.com/grafana/grafana-iot-twinmaker-app/pull/724)

## 2.1.6

- fix(deps): update dependency brace-expansion to v2.0.3 [security]
- fix(deps): update dependency @xmldom/xmldom to v0.8.12 [security]
- fix(deps): update dependency react-router to v6.30.3 [security]
- fix(deps): update dependency react-router-dom-v5-compat to v6.30.3 [security]
- fix(deps): update dependency @remix-run/router to v1.23.2 [security]
- fix(deps): update dependency validator to v13.15.20 [security]
- fix(deps): update dependency lodash to v4.17.23 [security]
- fix(deps): update dependency lodash-es to v4.17.23 [security]
- fix(deps): update dependency js-yaml to v4.1.1 [security]
- fix(deps): update dependency protobufjs to v7.5.5 [security]
- fix(deps): update dependency immutable to v4.3.8/v5.1.5 [security]
- fix(deps): update dependency flatted to v3.4.0 [security]
- fix(deps): update dependency undici to v7.24.0 [security]
- fix(deps): update dependency minimatch to v3.1.3/v9.0.6 [security]
- fix(deps): update dependency picomatch to v4.0.4 [security]

## 2.1.5

- fix(deps): update go patch updates in [#672](https://github.com/grafana/grafana-iot-twinmaker-app/pull/672)
- fix: fix generated code returning undefined `this` in callbacks for panels in [#682](https://github.com/grafana/grafana-iot-twinmaker-app/pull/682)
- chore(deps): update dependency semver to ^7.7.3 in [#683](https://github.com/grafana/grafana-iot-twinmaker-app/pull/683)
- fix(deps): update module github.com/grafana/grafana-plugin-sdk-go to v0.290.0 in [#666](https://github.com/grafana/grafana-iot-twinmaker-app/pull/666)
- chore: update push+publish workflows in [#680](https://github.com/grafana/grafana-iot-twinmaker-app/pull/680)
- chore(deps): update dependency sass-loader to v16.0.7 in [#677](https://github.com/grafana/grafana-iot-twinmaker-app/pull/677)
- chore(deps): update module go.opentelemetry.io/otel/sdk to v1.40.0 [security] in [#681](https://github.com/grafana/grafana-iot-twinmaker-app/pull/681)
- chore(deps): update dependency @grafana/scenes to v6.52.13 in [#676](https://github.com/grafana/grafana-iot-twinmaker-app/pull/676)
- chore(deps): update actions/checkout digest to de0fac2 in [#675](https://github.com/grafana/grafana-iot-twinmaker-app/pull/675)
- chore(deps): update dependency @grafana/plugin-e2e to ^3.2.1 in [#673](https://github.com/grafana/grafana-iot-twinmaker-app/pull/673)
- chore(deps): update dependency fast-xml-parser to v5 [security] in [#674](https://github.com/grafana/grafana-iot-twinmaker-app/pull/674)
- chore(deps): update dependency sass to v1.97.3 in [#671](https://github.com/grafana/grafana-iot-twinmaker-app/pull/671)
- chore(deps): update dependency @testing-library/react to v16.3.2 in [#668](https://github.com/grafana/grafana-iot-twinmaker-app/pull/668)
- chore(deps): update dependency @grafana/scenes to v6.52.12 in [#670](https://github.com/grafana/grafana-iot-twinmaker-app/pull/670)
- chore(deps): update dependency eslint-plugin-jsdoc to v62 in [#659](https://github.com/grafana/grafana-iot-twinmaker-app/pull/659)
- chore(deps): update dependency prettier to ^3.8.0 in [#665](https://github.com/grafana/grafana-iot-twinmaker-app/pull/665)
- chore(deps): update dependency @grafana/scenes to v6.52.10 in [#662](https://github.com/grafana/grafana-iot-twinmaker-app/pull/662)
- fix(deps): update go patch updates in [#664](https://github.com/grafana/grafana-iot-twinmaker-app/pull/664)
- chore(deps): update dependency react-router-dom to v6.30.3 in [#663](https://github.com/grafana/grafana-iot-twinmaker-app/pull/663)
- chore(deps): update dependency @grafana/plugin-e2e to ^3.1.1 in [#661](https://github.com/grafana/grafana-iot-twinmaker-app/pull/661)
- chore(deps): update dependency @types/uuid to v11 in [#656](https://github.com/grafana/grafana-iot-twinmaker-app/pull/656)
- chore(deps): update dependency sass to v1.97.2 in [#641](https://github.com/grafana/grafana-iot-twinmaker-app/pull/641)
- chore(deps): update actions/checkout action to v6 in [#649](https://github.com/grafana/grafana-iot-twinmaker-app/pull/649)
- chore(deps): update dependency eslint-plugin-jsdoc to ^61.5.0 in [#658](https://github.com/grafana/grafana-iot-twinmaker-app/pull/658)
- chore(deps): update dependency eslint-plugin-jsdoc to v61 in [#657](https://github.com/grafana/grafana-iot-twinmaker-app/pull/657)
- fix(deps): update dependency @grafana/aws-sdk to v0.8.3 in [#647](https://github.com/grafana/grafana-iot-twinmaker-app/pull/647)
- chore(deps): update yarn to v4.12.0 in [#646](https://github.com/grafana/grafana-iot-twinmaker-app/pull/646)
- chore(deps): update dependency @grafana/eslint-config to v9 in [#650](https://github.com/grafana/grafana-iot-twinmaker-app/pull/650)
- chore(deps): update testing-library monorepo in [#645](https://github.com/grafana/grafana-iot-twinmaker-app/pull/645)
- fix(deps): update dependency @grafana/plugin-ui to ^0.12.0 in [#648](https://github.com/grafana/grafana-iot-twinmaker-app/pull/648)
- chore(deps): update dependency @grafana/plugin-e2e to v3 in [#651](https://github.com/grafana/grafana-iot-twinmaker-app/pull/651)
- chore(deps): update dependency three-stdlib to v2.36.1 in [#642](https://github.com/grafana/grafana-iot-twinmaker-app/pull/642)
- chore(deps): update dependency webpack to ^5.104.1 in [#643](https://github.com/grafana/grafana-iot-twinmaker-app/pull/643)
- chore(deps): update dependency ramda to v0.32.0 in [#640](https://github.com/grafana/grafana-iot-twinmaker-app/pull/640)
- chore(deps): update dependency jest-environment-jsdom to ^30.2.0 in [#639](https://github.com/grafana/grafana-iot-twinmaker-app/pull/639)
- chore(deps): update dependency dompurify to v3.3.1 in [#638](https://github.com/grafana/grafana-iot-twinmaker-app/pull/638)
- chore(deps): update dependency cspell to ^9.4.0 in [#637](https://github.com/grafana/grafana-iot-twinmaker-app/pull/637)
- chore(deps): update dependency @swc/core to ^1.15.8 in [#634](https://github.com/grafana/grafana-iot-twinmaker-app/pull/634)
- chore(deps): update dependency @react-three/drei to v8.20.2 in [#633](https://github.com/grafana/grafana-iot-twinmaker-app/pull/633)
- chore(deps): update dependency @playwright/test to v1.57.0 in [#632](https://github.com/grafana/grafana-iot-twinmaker-app/pull/632)
- chore(deps): update dependency @types/three to v0.182.0 in [#635](https://github.com/grafana/grafana-iot-twinmaker-app/pull/635)
- chore(deps): update dependency @grafana/plugin-e2e to ^2.2.3 in [#630](https://github.com/grafana/grafana-iot-twinmaker-app/pull/630)
- chore(deps): update dependency react-router-dom to v6.30.2 in [#627](https://github.com/grafana/grafana-iot-twinmaker-app/pull/627)
- chore(deps): update dependency @grafana/scenes to v6.52.1 in [#631](https://github.com/grafana/grafana-iot-twinmaker-app/pull/631)
- use prod environment for cd workflow in [#624](https://github.com/grafana/grafana-iot-twinmaker-app/pull/624)
- chore(deps): update dependency fast-xml-parser to v4.5.3 in [#621](https://github.com/grafana/grafana-iot-twinmaker-app/pull/621)
- chore(deps): update dependency @matterport/webcomponent to v0.1.45 in [#610](https://github.com/grafana/grafana-iot-twinmaker-app/pull/610)
- chore(deps): update dependency parse-duration to v2.1.5 in [#626](https://github.com/grafana/grafana-iot-twinmaker-app/pull/626)
- chore(deps): update dependency @types/testing-library__jest-dom to v5.14.9 in [#612](https://github.com/grafana/grafana-iot-twinmaker-app/pull/612)
- chore(deps): update dependency @matterport/r3f to v0.2.7 in [#562](https://github.com/grafana/grafana-iot-twinmaker-app/pull/562)
- chore(deps): update dependency @react-three/fiber to v7.0.29 in [#611](https://github.com/grafana/grafana-iot-twinmaker-app/pull/611)
- chore(deps): update module golang.org/x/crypto to v0.45.0 [security] in [#584](https://github.com/grafana/grafana-iot-twinmaker-app/pull/584)
- Update to use self-hosted renovate and remove dependabot in [#623](https://github.com/grafana/grafana-iot-twinmaker-app/pull/623)
- Bump github.com/grafana/grafana-aws-sdk from 1.4.0 to 1.4.2 in [#622](https://github.com/grafana/grafana-iot-twinmaker-app/pull/622)
- Bump js-yaml from 3.14.1 to 3.14.2 in [#619](https://github.com/grafana/grafana-iot-twinmaker-app/pull/619)
- Bump min-document from 2.19.0 to 2.19.2 in [#618](https://github.com/grafana/grafana-iot-twinmaker-app/pull/618)
- Bump glob from 11.0.3 to 11.1.0 in [#616](https://github.com/grafana/grafana-iot-twinmaker-app/pull/616)
- Bump tar from 7.5.1 to 7.5.2 in [#615](https://github.com/grafana/grafana-iot-twinmaker-app/pull/615)
- Bump github.com/aws/aws-sdk-go-v2/service/sts from 1.41.4 to 1.41.5 in the aws-sdk-go-v2 group in [#609](https://github.com/grafana/grafana-iot-twinmaker-app/pull/609)
- Bump the aws-sdk-go-v2 group with 2 updates in [#608](https://github.com/grafana/grafana-iot-twinmaker-app/pull/608)
- Bump the aws-sdk-go-v2 group with 3 updates in [#606](https://github.com/grafana/grafana-iot-twinmaker-app/pull/606)
- update ci-cd workflows to v4.3.0 in [#602](https://github.com/grafana/grafana-iot-twinmaker-app/pull/602)
- Bump github.com/aws/aws-sdk-go-v2/service/sts from 1.41.1 to 1.41.2 in the aws-sdk-go-v2 group in [#605](https://github.com/grafana/grafana-iot-twinmaker-app/pull/605)
- Bump github.com/aws/aws-sdk-go-v2/service/sts from 1.40.2 to 1.41.1 in the aws-sdk-go-v2 group in [#604](https://github.com/grafana/grafana-iot-twinmaker-app/pull/604)
- Bump github.com/aws/aws-sdk-go-v2/service/iottwinmaker from 1.29.13 to 1.29.14 in the aws-sdk-go-v2 group in [#603](https://github.com/grafana/grafana-iot-twinmaker-app/pull/603)
- Bump github.com/grafana/grafana-plugin-sdk-go from 0.283.0 to 0.284.0 in [#600](https://github.com/grafana/grafana-iot-twinmaker-app/pull/600)
- Bump github.com/aws/aws-sdk-go-v2/service/iottwinmaker from 1.29.12 to 1.29.13 in the aws-sdk-go-v2 group in [#599](https://github.com/grafana/grafana-iot-twinmaker-app/pull/599)
- revert skip dev image for e2e tests in [#598](https://github.com/grafana/grafana-iot-twinmaker-app/pull/598)
- Bump github.com/grafana/grafana-aws-sdk from 1.3.1 to 1.4.0 in [#597](https://github.com/grafana/grafana-iot-twinmaker-app/pull/597)
- Bump github.com/aws/aws-sdk-go-v2/service/sts from 1.40.0 to 1.40.2 in the aws-sdk-go-v2 group in [#596](https://github.com/grafana/grafana-iot-twinmaker-app/pull/596)
- Bump github.com/aws/aws-sdk-go-v2/service/sts from 1.39.1 to 1.40.0 in the aws-sdk-go-v2 group in [#595](https://github.com/grafana/grafana-iot-twinmaker-app/pull/595)

## 2.1.4

- Bump github.com/grafana/grafana-plugin-sdk-go from 0.282.0 to 0.283.0 in [#593](https://github.com/grafana/grafana-iot-twinmaker-app/pull/593)
- Bump github.com/aws/aws-sdk-go-v2/service/iottwinmaker from 1.29.11 to 1.29.12 in the aws-sdk-go-v2 group in [#592](https://github.com/grafana/grafana-iot-twinmaker-app/pull/592)
- Bump github.com/aws/aws-sdk-go-v2/service/iottwinmaker from 1.29.10 to 1.29.11 in the aws-sdk-go-v2 group in [#588](https://github.com/grafana/grafana-iot-twinmaker-app/pull/588)
- Bump github.com/grafana/grafana-plugin-sdk-go from 0.281.0 to 0.282.0 in [#589](https://github.com/grafana/grafana-iot-twinmaker-app/pull/589)
- Bump github.com/aws/aws-sdk-go-v2/service/sts from 1.39.0 to 1.39.1 in the aws-sdk-go-v2 group in [#586](https://github.com/grafana/grafana-iot-twinmaker-app/pull/586)
- Bump github.com/aws/aws-sdk-go-v2/service/sts from 1.38.9 to 1.39.0 in the aws-sdk-go-v2 group in [#585](https://github.com/grafana/grafana-iot-twinmaker-app/pull/585)
- Bump the aws-sdk-go-v2 group with 2 updates in [#583](https://github.com/grafana/grafana-iot-twinmaker-app/pull/583)
- Bump github.com/aws/smithy-go from 1.23.1 to 1.23.2 in [#582](https://github.com/grafana/grafana-iot-twinmaker-app/pull/582)
- Bump the aws-sdk-go-v2 group with 2 updates in [#581](https://github.com/grafana/grafana-iot-twinmaker-app/pull/581)
- Publish to every environment on Cloud and Add On-Prem promotion in [#577](https://github.com/grafana/grafana-iot-twinmaker-app/pull/577)
- Bump jest from 30.0.5 to 30.2.0 in [#579](https://github.com/grafana/grafana-iot-twinmaker-app/pull/579)
- Bump cytoscape from 3.33.0 to 3.33.1 in [#578](https://github.com/grafana/grafana-iot-twinmaker-app/pull/578)
- Bump @grafana/scenes from 6.20.2 to 6.42.2 in [#576](https://github.com/grafana/grafana-iot-twinmaker-app/pull/576)
- Bump actions/setup-node from 5 to 6 in [#575](https://github.com/grafana/grafana-iot-twinmaker-app/pull/575)
- Bump the npm-patch-dev-dependencies group with 6 updates in [#574](https://github.com/grafana/grafana-iot-twinmaker-app/pull/574)
- Bump the aws-sdk-go-v2 group with 3 updates in [#573](https://github.com/grafana/grafana-iot-twinmaker-app/pull/573)
- Bump eslint-plugin-jsdoc from 51.4.1 to 60.5.0 in [#571](https://github.com/grafana/grafana-iot-twinmaker-app/pull/571)
- Bump actions/setup-node from 4 to 5 in [#516](https://github.com/grafana/grafana-iot-twinmaker-app/pull/516)
- Bump actions/stale from 9 to 10 in [#515](https://github.com/grafana/grafana-iot-twinmaker-app/pull/515)
- Bump github.com/aws/aws-sdk-go-v2/service/sts from 1.38.7 to 1.38.8 in the aws-sdk-go-v2 group in [#572](https://github.com/grafana/grafana-iot-twinmaker-app/pull/572)

## 2.1.3

- Bump transitive dep brace-expansion to 1.1.12 and 2.0.2 in [#564](https://github.com/grafana/grafana-iot-twinmaker-app/pull/564)
- Bump the aws-sdk-go-v2 group with 3 updates in [#567](https://github.com/grafana/grafana-iot-twinmaker-app/pull/567)
- Bump github.com/grafana/grafana-aws-sdk from 1.3.0 to 1.3.1 in [#568](https://github.com/grafana/grafana-iot-twinmaker-app/pull/568)
- Bump github.com/aws/smithy-go from 1.23.0 to 1.23.1 in [#565](https://github.com/grafana/grafana-iot-twinmaker-app/pull/565)
- Bump github.com/grafana/grafana-plugin-sdk-go from 0.280.0 to 0.281.0 in [#556](https://github.com/grafana/grafana-iot-twinmaker-app/pull/556)
- Update gitignore for yarn files in [#546](https://github.com/grafana/grafana-iot-twinmaker-app/pull/546)
- Upgrade yarn to v4.10.3 in [#536](https://github.com/grafana/grafana-iot-twinmaker-app/pull/536)
- Chore: Move docs to docs/sources to enable publishing to website in [#538](https://github.com/grafana/grafana-iot-twinmaker-app/pull/538)
- Bump the aws-sdk-go-v2 group with 3 updates in [#541](https://github.com/grafana/grafana-iot-twinmaker-app/pull/541)
- Bump github.com/grafana/grafana-aws-sdk from 1.2.0 to 1.3.0 in [#542](https://github.com/grafana/grafana-iot-twinmaker-app/pull/542)
- Bump github.com/grafana/grafana-plugin-sdk-go from 0.279.0 to 0.280.0 in [#539](https://github.com/grafana/grafana-iot-twinmaker-app/pull/539)
- CD: Publish Github release directly, skipping draft step in [#535](https://github.com/grafana/grafana-iot-twinmaker-app/pull/535)
- Bump the aws-sdk-go-v2 group with 3 updates in [#534](https://github.com/grafana/grafana-iot-twinmaker-app/pull/534)
- Bump @types/node from 24.2.0 to 24.4.0 in [#532](https://github.com/grafana/grafana-iot-twinmaker-app/pull/532)
- Update workflows and templates in [#522](https://github.com/grafana/grafana-iot-twinmaker-app/pull/522)
- Update dependabot groups in [#521](https://github.com/grafana/grafana-iot-twinmaker-app/pull/521)
- Bump typescript from 5.8.3 to 5.9.2 in [#529](https://github.com/grafana/grafana-iot-twinmaker-app/pull/529)
- Bump actions/checkout from 4 to 5 in [#488](https://github.com/grafana/grafana-iot-twinmaker-app/pull/488)
- Bump copy-webpack-plugin from 13.0.0 to 13.0.1 in [#528](https://github.com/grafana/grafana-iot-twinmaker-app/pull/528)
- Bump @typescript-eslint/eslint-plugin from 8.38.0 to 8.42.0 in [#526](https://github.com/grafana/grafana-iot-twinmaker-app/pull/526)
- Bump webpack from 5.101.0 to 5.101.3 in [#525](https://github.com/grafana/grafana-iot-twinmaker-app/pull/525)
- Bump github.com/aws/aws-sdk-go-v2/service/iottwinmaker from 1.29.3 to 1.29.4 in [#523](https://github.com/grafana/grafana-iot-twinmaker-app/pull/523)
- Bump github.com/aws/aws-sdk-go-v2/service/sts from 1.38.3 to 1.38.4 in [#524](https://github.com/grafana/grafana-iot-twinmaker-app/pull/524)
- Bump @types/three from 0.178.1 to 0.179.0 in [#494](https://github.com/grafana/grafana-iot-twinmaker-app/pull/494)
- Bump @typescript-eslint/parser from 8.38.0 to 8.42.0 in [#520](https://github.com/grafana/grafana-iot-twinmaker-app/pull/520)
- Bump github.com/aws/aws-sdk-go-v2/service/iottwinmaker from 1.29.2 to 1.29.3 in [#519](https://github.com/grafana/grafana-iot-twinmaker-app/pull/519)
- Bump github.com/aws/aws-sdk-go-v2/service/sts from 1.38.2 to 1.38.3 in [#518](https://github.com/grafana/grafana-iot-twinmaker-app/pull/518)
- Bump github.com/aws/aws-sdk-go-v2/service/iottwinmaker from 1.29.1 to 1.29.2 in [#517](https://github.com/grafana/grafana-iot-twinmaker-app/pull/517)
- Bump github.com/aws/aws-sdk-go-v2/service/iottwinmaker from 1.28.2 to 1.29.1 in [#514](https://github.com/grafana/grafana-iot-twinmaker-app/pull/514)
- Bump github.com/aws/aws-sdk-go-v2/service/sts from 1.38.1 to 1.38.2 in [#510](https://github.com/grafana/grafana-iot-twinmaker-app/pull/510)
- Bump github.com/aws/aws-sdk-go-v2/service/sts from 1.37.1 to 1.38.0 in [#509](https://github.com/grafana/grafana-iot-twinmaker-app/pull/509)
- Bump github.com/grafana/grafana-aws-sdk from 1.1.1 to 1.2.0 in [#507](https://github.com/grafana/grafana-iot-twinmaker-app/pull/507)
- Bump github.com/stretchr/testify from 1.11.0 to 1.11.1 in [#508](https://github.com/grafana/grafana-iot-twinmaker-app/pull/508)
- Bump github.com/aws/aws-sdk-go-v2/service/sts from 1.37.0 to 1.37.1 in [#503](https://github.com/grafana/grafana-iot-twinmaker-app/pull/503)
- Bump github.com/stretchr/testify from 1.10.0 to 1.11.0 in [#504](https://github.com/grafana/grafana-iot-twinmaker-app/pull/504)
- Bump github.com/aws/aws-sdk-go-v2 from 1.38.1 to 1.38.2 in [#506](https://github.com/grafana/grafana-iot-twinmaker-app/pull/506)
- Bump github.com/grafana/grafana-plugin-sdk-go from 0.278.0 to 0.279.0 in [#502](https://github.com/grafana/grafana-iot-twinmaker-app/pull/502)
- Bump github.com/aws/aws-sdk-go-v2/service/sts from 1.35.1 to 1.37.0 in [#497](https://github.com/grafana/grafana-iot-twinmaker-app/pull/497)
- Bump github.com/aws/aws-sdk-go-v2/service/iottwinmaker from 1.28.0 to 1.28.2 in [#500](https://github.com/grafana/grafana-iot-twinmaker-app/pull/500)
- Bump github.com/grafana/grafana-aws-sdk from 1.1.0 to 1.1.1 in [#495](https://github.com/grafana/grafana-iot-twinmaker-app/pull/495)
- Bump github.com/aws/aws-sdk-go-v2/service/iottwinmaker from 1.26.0 to 1.28.0 in [#496](https://github.com/grafana/grafana-iot-twinmaker-app/pull/496)
- Bump eslint-config-prettier from 10.1.5 to 10.1.8 in [#492](https://github.com/grafana/grafana-iot-twinmaker-app/pull/492)
- Bump @types/node from 24.0.14 to 24.2.0 in [#491](https://github.com/grafana/grafana-iot-twinmaker-app/pull/491)
- Bump @typescript-eslint/eslint-plugin from 8.34.0 to 8.38.0 in [#486](https://github.com/grafana/grafana-iot-twinmaker-app/pull/486)
- Bump webpack from 5.100.2 to 5.101.0 in [#487](https://github.com/grafana/grafana-iot-twinmaker-app/pull/487)

## 2.1.2

- Dependencies:
  - Add resolution for parse-duration in [#484](https://github.com/grafana/grafana-iot-twinmaker-app/pull/484)
  - Bump jest from 30.0.4 to 30.0.5 in [#482](https://github.com/grafana/grafana-iot-twinmaker-app/pull/482)
  - Bump @eslint/js from 9.31.0 to 9.32.0 in [#481](https://github.com/grafana/grafana-iot-twinmaker-app/pull/481)
  - Bump eslint-plugin-prettier from 5.5.3 to 5.5.4 in [#479](https://github.com/grafana/grafana-iot-twinmaker-app/pull/479)
  - Bump @playwright/test from 1.54.1 to 1.54.2 in [#480](https://github.com/grafana/grafana-iot-twinmaker-app/pull/480)
  - Bump cytoscape from 3.32.1 to 3.33.0 in [#478](https://github.com/grafana/grafana-iot-twinmaker-app/pull/478)
  - Bump webpack-shell-plugin-next from 2.3.2 to 2.3.3 in [#474](https://github.com/grafana/grafana-iot-twinmaker-app/pull/474)
  - Bump @grafana/plugin-ui from 0.10.8 to 0.10.9 in [#471](https://github.com/grafana/grafana-iot-twinmaker-app/pull/471)
  - Bump @types/three from 0.177.0 to 0.178.1 in [#470](https://github.com/grafana/grafana-iot-twinmaker-app/pull/470)

## 2.1.1

- Add support for auto-merging dependabot updates in [#410](https://github.com/grafana/grafana-iot-twinmaker-app/pull/410)
- Remove pr_commands in [#417](https://github.com/grafana/grafana-iot-twinmaker-app/pull/417)
- Chore: Migrate to Github actions in [#409](https://github.com/grafana/grafana-iot-twinmaker-app/pull/409)
- Tweak dependabot schedule in [#458](https://github.com/grafana/grafana-iot-twinmaker-app/pull/458)
- Dependencies:
  - Bump github.com/aws/aws-sdk-go-v2/service/iottwinmaker from 1.25.5 to 1.26.0 in [#472](https://github.com/grafana/grafana-iot-twinmaker-app/pull/472)
  - Bump github.com/aws/aws-sdk-go-v2 from 1.37.0 to 1.37.2 in [#476](https://github.com/grafana/grafana-iot-twinmaker-app/pull/476)
  - Bump github.com/aws/aws-sdk-go-v2/service/sts from 1.35.0 to 1.35.1 in [#475](https://github.com/grafana/grafana-iot-twinmaker-app/pull/475)
  - Bump github.com/aws/aws-sdk-go-v2/service/sts from 1.34.1 to 1.35.0 in [#469](https://github.com/grafana/grafana-iot-twinmaker-app/pull/469)
  - Remove @types/glob in [#449](https://github.com/grafana/grafana-iot-twinmaker-app/pull/449)
  - Bump the grafana-dependencies group and update create plugin dependencies in [#460](https://github.com/grafana/grafana-iot-twinmaker-app/pull/460)
  - Bump @grafana/plugin-e2e from 2.1.7 to 2.1.8 in [#467](https://github.com/grafana/grafana-iot-twinmaker-app/pull/467)
  - Bump @swc/core from 1.13.1 to 1.13.3 in [#466](https://github.com/grafana/grafana-iot-twinmaker-app/pull/466)
  - Bump jest-environment-jsdom from 30.0.4 to 30.0.5 in [#465](https://github.com/grafana/grafana-iot-twinmaker-app/pull/465)
  - Bump @grafana/plugin-ui from 0.10.7 to 0.10.8 in [#464](https://github.com/grafana/grafana-iot-twinmaker-app/pull/464)
  - Bump eslint-plugin-prettier from 5.5.1 to 5.5.3 in [#463](https://github.com/grafana/grafana-iot-twinmaker-app/pull/463)
  - Bump @testing-library/dom from 10.4.0 to 10.4.1 in [#462](https://github.com/grafana/grafana-iot-twinmaker-app/pull/462)
  - Bump @testing-library/jest-dom from 6.6.3 to 6.6.4 in [461](https://github.com/grafana/grafana-iot-twinmaker-app/pull/461)
  - Bump @grafana/plugin-e2e from 2.1.6 to 2.1.7 in [#447](https://github.com/grafana/grafana-iot-twinmaker-app/pull/447)
  - Bump @swc/core from 1.12.14 to 1.13.0 in [#457](https://github.com/grafana/grafana-iot-twinmaker-app/pull/457)
  - Bump cspell from 9.1.5 to 9.2.0 in [#445](https://github.com/grafana/grafana-iot-twinmaker-app/pull/445)
  - Bump @typescript-eslint/parser from 8.34.0 to 8.36.0 in [#451](https://github.com/grafana/grafana-iot-twinmaker-app/pull/451)
  - Bump github.com/grafana/grafana-aws-sdk from 1.0.6 to 1.1.0 in [#459](https://github.com/grafana/grafana-iot-twinmaker-app/pull/459)
  - Bump github.com/aws/aws-sdk-go-v2/service/sts from 1.34.0 to 1.34.1 in [#455](https://github.com/grafana/grafana-iot-twinmaker-app/pull/455)
  - Bump github.com/aws/aws-sdk-go-v2/service/iottwinmaker from 1.25.4 to 1.25.5 in [#452](https://github.com/grafana/grafana-iot-twinmaker-app/pull/452)
  - Bump github.com/grafana/grafana-aws-sdk from 1.0.5 to 1.0.6 in [#454](https://github.com/grafana/grafana-iot-twinmaker-app/pull/454)
  - Bump github.com/aws/smithy-go from 1.22.4 to 1.22.5 in [#456](https://github.com/grafana/grafana-iot-twinmaker-app/pull/456)
  - Bump github.com/grafana/grafana-aws-sdk from 0.38.7 to 1.0.5 in [#426](https://github.com/grafana/grafana-iot-twinmaker-app/pull/426)
  - Bump @types/lodash from 4.17.17 to 4.17.20 in [#443](https://github.com/grafana/grafana-iot-twinmaker-app/pull/443)
  - Bump @types/node from 24.0.3 to 24.0.14 in [#442](https://github.com/grafana/grafana-iot-twinmaker-app/pull/442)
  - Bump eslint-plugin-jsdoc from 51.4.0 to 51.4.1 in [#444](https://github.com/grafana/grafana-iot-twinmaker-app/pull/444)
  - Bump eslint from 9.29.0 to 9.31.0 in [#441](https://github.com/grafana/grafana-iot-twinmaker-app/pull/441)
  - Bump @swc/jest from 0.2.38 to 0.2.39 in [#440](https://github.com/grafana/grafana-iot-twinmaker-app/pull/440)
  - Bump @playwright/test from 1.53.0 to 1.54.1 in [#439](https://github.com/grafana/grafana-iot-twinmaker-app/pull/439)
  - Bump @babel/core from 7.27.4 to 7.28.0 in [#436](https://github.com/grafana/grafana-iot-twinmaker-app/pull/436)
  - Bump @grafana/plugin-e2e from 2.1.5 to 2.1.6 in [#437](https://github.com/grafana/grafana-iot-twinmaker-app/pull/437)
  - Bump eslint-plugin-prettier from 5.4.1 to 5.5.1 in [#438](https://github.com/grafana/grafana-iot-twinmaker-app/pull/438)
  - Bump jest-environment-jsdom from 30.0.0 to 30.0.4 in [#435](https://github.com/grafana/grafana-iot-twinmaker-app/pull/435)
  - Bump github.com/grafana/grafana-plugin-sdk-go from 0.277.1 to 0.278.0 in [#434](https://github.com/grafana/grafana-iot-twinmaker-app/pull/434)
  - Bump jest from 30.0.0 to 30.0.4 in [#433](https://github.com/grafana/grafana-iot-twinmaker-app/pull/433)
  - Bump github.com/aws/aws-sdk-go-v2/service/iottwinmaker from 1.25.3 to 1.25.4 in [#420](https://github.com/grafana/grafana-iot-twinmaker-app/pull/420)
  - Bump github.com/aws/aws-sdk-go-v2/service/sts from 1.33.21 to 1.34.0 in [#425](https://github.com/grafana/grafana-iot-twinmaker-app/pull/425)
  - Bump @grafana/plugin-ui from 0.10.6 to 0.10.7 in [#432](https://github.com/grafana/grafana-iot-twinmaker-app/pull/432)
  - Bump @swc/core from 1.12.1 to 1.12.14 in [#430](https://github.com/grafana/grafana-iot-twinmaker-app/pull/430)
  - Bump eslint-plugin-jsdoc from 51.0.1 to 51.4.0 in [#431](https://github.com/grafana/grafana-iot-twinmaker-app/pull/429)
  - Bump cytoscape from 3.32.0 to 3.32.1 in [#429](https://github.com/grafana/grafana-iot-twinmaker-app/pull/429)
  - Bump @grafana/plugin-e2e from 2.0.5 to 2.1.5 in [#424](https://github.com/grafana/grafana-iot-twinmaker-app/pull/424)
  - Bump cspell from 9.1.1 to 9.1.5 in [#423](https://github.com/grafana/grafana-iot-twinmaker-app/pull/423)
  - Bump the grafana-dependencies group with 4 updates in [#422](https://github.com/grafana/grafana-iot-twinmaker-app/pull/427)
  - Bump webpack from 5.99.9 to 5.100.2 in [#427](https://github.com/grafana/grafana-iot-twinmaker-app/pull/427)
  - Bump prettier from 3.5.3 to 3.6.2 in [#428](https://github.com/grafana/grafana-iot-twinmaker-app/pull/428)

## 2.1.0

- Add PDC support in [#386](https://github.com/grafana/grafana-iot-twinmaker-app/pull/386)
- Update to aws-sdk-go-v2 and grafana-aws-sdk new style authentication in [#373](https://github.com/grafana/grafana-iot-twinmaker-app/pull/373)
- Dependency updates:
  - Bump the all-node-dependencies group across 1 directory with 30 updates in [#406](https://github.com/grafana/grafana-iot-twinmaker-app/pull/406)
  - Bump the all-go-dependencies group across 1 directory with 4 updates [#405](https://github.com/grafana/grafana-iot-twinmaker-app/pull/405)

## 2.0.2

- Dependency updates:
  - Bump the all-node-dependencies group with 10 updates in [#394](https://github.com/grafana/grafana-iot-twinmaker-app/pull/394)
  - Bump github.com/grafana/grafana-plugin-sdk-go from 0.277.0 to 0.277.1 in the all-go-dependencies group in [#393](https://github.com/grafana/grafana-iot-twinmaker-app/pull/393)
  - Bump the all-node-dependencies group across 1 directory with 31 updates in [#389](https://github.com/grafana/grafana-iot-twinmaker-app/pull/389)
  - Bump golang.org/x/net from 0.36.0 to 0.38.0 in the go_modules group in [#381](https://github.com/grafana/grafana-iot-twinmaker-app/pull/381)
  - Bump the all-go-dependencies group across 1 directory with 3 updates in [#387](https://github.com/grafana/grafana-iot-twinmaker-app/pull/387)

## 2.0.1

- Chore: add label to external contributions in [#358](https://github.com/grafana/grafana-iot-twinmaker-app/pull/358)
- Migrate dashboard utils to Scenes in [#383](https://github.com/grafana/grafana-iot-twinmaker-app/pull/383)
- Remove TwinmakerPanel query code in [#382](https://github.com/grafana/grafana-iot-twinmaker-app/pull/382)
- Update pr-commands.yml in [#391](https://github.com/grafana/grafana-iot-twinmaker-app/pull/391)
- Use vault to generate token in [#390](https://github.com/grafana/grafana-iot-twinmaker-app/pull/390)
- Update github actions files in [#388](https://github.com/grafana/grafana-iot-twinmaker-app/pull/388)
- Dependency updates:
  - Bump node dependencies in [#365](https://github.com/grafana/grafana-iot-twinmaker-app/pull/365), [#371](https://github.com/grafana/grafana-iot-twinmaker-app/pull/371), [#372](https://github.com/grafana/grafana-iot-twinmaker-app/pull/372), [#363](https://github.com/grafana/grafana-iot-twinmaker-app/pull/363), [#360](https://github.com/grafana/grafana-iot-twinmaker-app/pull/360), [#353](https://github.com/grafana/grafana-iot-twinmaker-app/pull/353)
  - Bump go dependencies in [#351](https://github.com/grafana/grafana-iot-twinmaker-app/pull/351), [#354](https://github.com/grafana/grafana-iot-twinmaker-app/pull/354), [#359](https://github.com/grafana/grafana-iot-twinmaker-app/pull/359), [#362](https://github.com/grafana/grafana-iot-twinmaker-app/pull/362), [#364](https://github.com/grafana/grafana-iot-twinmaker-app/pull/364), [#368](https://github.com/grafana/grafana-iot-twinmaker-app/pull/368), [#374](https://github.com/grafana/grafana-iot-twinmaker-app/pull/374)

## 2.0.0

- Migrate to plugin-ui from grafana/experimental in [#344](https://github.com/grafana/grafana-iot-twinmaker-app/pull/344)
- Dependabot config: Ignore react and react-dom major updates in [#331](https://github.com/grafana/grafana-iot-twinmaker-app/pull/331)
- Add e2e smoke tests in [#336](https://github.com/grafana/grafana-iot-twinmaker-app/pull/336)
- Dependency updates:
  - Bump github.com/grafana/grafana-plugin-sdk-go from 0.260.3 to 0.261.0 in the all-go-dependencies group in [#346](https://github.com/grafana/grafana-iot-twinmaker-app/pull/346)
  - Bumps the all-node-dependencies group with 21 updates in [#341](https://github.com/grafana/grafana-iot-twinmaker-app/pull/341)
  - Bump the npm_and_yarn group with 2 updates in [#330](https://github.com/grafana/grafana-iot-twinmaker-app/pull/330)
  - Bump golang.org/x/crypto from 0.29.0 to 0.31.0 in the go_modules group in [#329](https://github.com/grafana/grafana-iot-twinmaker-app/pull/329)
  - Bump the all-go-dependencies group across 1 directory with 2 updates in [#338](https://github.com/grafana/grafana-iot-twinmaker-app/pull/338)
  - Bump dompurify to 3.2.3 in [#349](https://github.com/grafana/grafana-iot-twinmaker-app/pull/349)

## 1.18.3

- Dependency updates:
  - Node in [#325](https://github.com/grafana/grafana-iot-twinmaker-app/pull/325), [#326](https://github.com/grafana/grafana-iot-twinmaker-app/pull/326), [#315](https://github.com/grafana/grafana-iot-twinmaker-app/pull/315), [#316](https://github.com/grafana/grafana-iot-twinmaker-app/pull/316), [#312](https://github.com/grafana/grafana-iot-twinmaker-app/pull/312):
    - actions/checkout@v3 to actions/checkout@v4
    - actions actions/setup-node@v3 to actions/setup-node@v4
    - Bump ws from 8.13.0 to 8.18.0
    - Bump micromatch from 4.0.5 to 4.0.8
    - Bump webpack from 5.93.0 to 5.94.0
    - @emotion/css from 11.11.2 to 11.13.5
    - @grafana/aws-sdk from 0.4.1 to 0.5.0
    - @grafana/data from 10.4.5 to 11.4.0
    - @grafana/experimental from 1.7.12 to 2.1.4
    - @grafana/runtime from 10.4.5 to 11.4.0
    - @grafana/schema from 10.4.5 to 11.4.0
    - @grafana/ui from 10.4.5 to 11.4.0
    - aws-sdk from 2.1450 to .0 2.1692.0
    - cytoscape from 3.26.0 to 3.30.4
    - react from 18.2.0 to 18.3.1
    - react-dom from 18.2.0 to 18.3.1
    - react-router-dom from 5.3.4 to 7.0.2
    - react-use from 17.5.0 to 17.5.1
    - tslib from 2.6.3 to 2.8.1
    - uuid from 8.3.2 to 11.0.3
    - @babel/core from 7.24.9 to 7.26.0
    - @grafana/eslint-config from 7.0.0 to 8.0.0
    - @grafana/tsconfig from 1.3.0- to rc1 2.0.0
    - @swc/core from 1.6.13 to 1.10.1
    - @swc/helpers from 0.5.12 to 0.5.15
    - @swc/jest from 0.2.36 to 0.2.37
    - @testing-library/dom from 10.3.2 to 10.4.0
    - @testing-library/jest-dom from 6.4.6 to 6.6.3
    - @types/testing-library\_\_jest-dom from 5.14.9 to 6.0.0
    - @testing-library/react from 16.0.0 to 16.1.0
    - @types/jest from 29.5.1 to 2 29.5.14
    - @types/node from 20.14. to 10 22.10.1
    - @types/three from 0.139. to 0 0.170.0
    - @types/three from 0.139. to 0 0.170.0
    - @types/uuid from 8.3.4 to 10.0.0
    - cspell from 8.11.0 to 8.16.1
    - eslint-plugin-prettier from 5.1.3 to 5.2.1
    - prettier from 3.3.3 to 3.4.2
    - sass from 1.77.8 to 1.82.0
    - sass-loader from 14.2.1 to 16.0.4
    - typescript from 5.5.3 to 5.7.2
    - webpack from 5.94.0 to 5.97.1
    - webpack-shell-plugin-next from 2.3.1 to 2.3.2
    - @types/lodash from 4.17.10 to 4.17.13
    - @grafana/plugin-sdk-go from v0.260.1 to v0.260.2
  - Go in [#324](https://github.com/grafana/grafana-iot-twinmaker-app/pull/324), [#327](https://github.com/grafana/grafana-iot-twinmaker-app/pull/327)
    - Updates github.com/aws/aws-sdk-go from 1.44.323 to 1.55.5
    - Updates github.com/grafana/grafana-aws-sdk from 0.20.0 to 0.31.4
    - Updates github.com/grafana/grafana-plugin-sdk-go from 0.240.0 to 0.258.0
    - Updates github.com/stretchr/testify from 1.9.0 to 1.10.0
    - Bump github.com/grafana/grafana-plugin-sdk-go from 0.258.0 to 0.260.1

## 1.18.2

- Upgrade IotAppKit dependency from [10.11.0 to 10.13.1](https://github.com/awslabs/iot-app-kit/compare/ts-config-v10.11.0...ts-config-v10.13.1)
- Adding basis universal transcoder to support DRACO compressed tiles [#321](https://github.com/grafana/grafana-iot-twinmaker-app/pull/321)
- Remove unused alarm panel [#307](https://github.com/grafana/grafana-iot-twinmaker-app/pull/307)
- Remove unused merge dashboard flow [#306](https://github.com/grafana/grafana-iot-twinmaker-app/pull/306)

## 1.18.1

- Bump fast-xml-parser dependency from [4.2.5 to 4.5.0](https://github.com/NaturalIntelligence/fast-xml-parser/compare/v4.2.5...v4.5.0)
- Resolve path-to-regexp dependency to [1.9.0](https://github.com/pillarjs/path-to-regexp/releases/tag/v1.9.0)

## 1.18.0

- Upgrade IotAppKit dependency from [10.8.1 to 10.11.0](https://github.com/awslabs/iot-app-kit/compare/root-v10.8.1...root-v10.11.0)

## 1.17.2

- Fix incorrect path for alarm configuration panel [#300](https://github.com/grafana/grafana-iot-twinmaker-app/pull/300)

## 1.17.1

- Chore: update dependencies [#293](https://github.com/grafana/grafana-iot-twinmaker-app/pull/293)

## 1.17.0

- fix(scene-viewer): Upgrade AppKit and UxSDK bundle for compatibility fix with Grafana runtime env [#291](https://github.com/grafana/grafana-iot-twinmaker-app/pull/291)
- Upgrade IotAppKit dependency from [10.6.1 to 10.8.1](https://github.com/awslabs/iot-app-kit/compare/root-v10.6.1...root-v10.8.1)
- [10.8.1](https://github.com/awslabs/iot-app-kit/compare/root-v10.8.0...root-v10.8.1) (2024-07-01)
- [10.8.0](https://github.com/awslabs/iot-app-kit/compare/root-v10.7.0...root-v10.8.0) (2024-06-24)
- [10.7.0](https://github.com/awslabs/iot-app-kit/compare/root-v10.6.1...root-v10.7.0) (2024-06-18)

## 1.16.0

- Use Grafana theme for config editor width in [#290](https://github.com/grafana/grafana-iot-twinmaker-app/pull/290)
- Migrate to new form styling in config and query editors in [#289](https://github.com/grafana/grafana-iot-twinmaker-app/pull/289)
- add nested plugin to app includes in [#288](https://github.com/grafana/grafana-iot-twinmaker-app/pull/288)
- Remove relative path info from executable field in [#282](https://github.com/grafana/grafana-iot-twinmaker-app/pull/282)

## 1.15.0

- Support for [Dynamic Scenes](https://docs.aws.amazon.com/iot-twinmaker/latest/guide/dynamic-scenes.html)
- Remove dummy cypress test and dependencies
- Upgrade IotAppKit dependency from [10.2.0 to 10.6.1](https://github.com/awslabs/iot-app-kit/compare/root-v10.2.0...root-v10.6.1)
- [10.6.1](https://github.com/awslabs/iot-app-kit/compare/root-v10.6.0...root-v10.6.1) (2024-06-13)
- [10.6.0](https://github.com/awslabs/iot-app-kit/compare/root-v10.5.0...root-v10.6.0) (2024-06-06)
- [10.5.0](https://github.com/awslabs/iot-app-kit/compare/root-v10.4.0...root-v10.5.0) (2024-05-30)
- [10.4.0](https://github.com/awslabs/iot-app-kit/compare/root-v10.3.0...root-v10.4.0) (2024-05-20)
- [10.3.0](https://github.com/awslabs/iot-app-kit/compare/root-v10.2.0...root-v10.3.0) (2024-05-10)

## 1.14.0

- New build for [security fixes in go 1.21.8](https://groups.google.com/g/golang-announce/c/5pwGVUPoMbg)

## 1.13.0

- Upgrade IotAppKit dependency from [9.6.0 to 10.2.0](https://github.com/awslabs/iot-app-kit/compare/root-v9.6.0...root-v10.2.0)
  - [10.2.0](https://github.com/awslabs/iot-app-kit/compare/root-v10.1.0...root-v10.2.0) (2024-03-29)
  - [10.1.0](https://github.com/awslabs/iot-app-kit/compare/root-v10.0.0...root-v10.1.0) (2024-03-21)
  - [10.0.0](https://github.com/awslabs/iot-app-kit/compare/root-v9.15.0...root-v10.0.0) (2024-02-28)
  - [9.15.0](https://github.com/awslabs/iot-app-kit/compare/root-v9.14.0...root-v9.15.0) (2024-02-01)
  - [9.14.0](https://github.com/awslabs/iot-app-kit/compare/root-v9.13.0...root-v9.14.0) (2024-01-18)
  - [9.13.0](https://github.com/awslabs/iot-app-kit/compare/root-v9.12.0...root-v9.13.0) (2024-01-05)
  - [9.12.0](https://github.com/awslabs/iot-app-kit/compare/root-v9.11.0...root-v9.12.0) (2023-12-18)
  - [9.11.0](https://github.com/awslabs/iot-app-kit/compare/root-v9.10.0...root-v9.11.0) (2023-12-07)
  - [9.10.0](https://github.com/awslabs/iot-app-kit/compare/root-v9.9.1...root-v9.10.0) (2023-12-07)
  - [9.9.1](https://github.com/awslabs/iot-app-kit/compare/root-v9.9.0...root-v9.9.1) (2023-12-06)
  - [9.9.0](https://github.com/awslabs/iot-app-kit/compare/root-v9.8.0...root-v9.9.0) (2023-12-05)
  - [9.8.0](https://github.com/awslabs/iot-app-kit/compare/root-v9.7.0...root-v9.8.0) (2023-11-25)
  - [9.7.0](https://github.com/awslabs/iot-app-kit/compare/root-v9.6.0...root-v9.7.0) (2023-11-21)

## 1.12.0

- Update grafana/aws-sdk-go to 0.20.0 in [#273](https://github.com/grafana/grafana-iot-twinmaker-app/pull/273)
- Upgrade UxSDK to add path query feature for query editor in [#272](https://github.com/grafana/grafana-iot-twinmaker-app/pull/272)

## 1.11.1

- Query Editor: Disable delete if only one filter, fix tooltip (new form styling) in [#268](https://github.com/grafana/grafana-iot-twinmaker-app/pull/268)
- GetPropertyValueHistory: Convert time objects to strings with nanosecond precision [#264](https://github.com/grafana/grafana-iot-twinmaker-app/pull/264)

## 1.11.0

- Support for new region cn-north-1 (BJS) in datasource

## 1.10.1

- Fixed scene loading issue for Grafana version 9.x and below

## 1.10.0

- Config editor: Fix workspace loading in new form styling in [#258](https://github.com/grafana/grafana-iot-twinmaker-app/pull/258)
- Add ramda 0.27.2 to resolutions in [#256](https://github.com/grafana/grafana-iot-twinmaker-app/pull/256)
- Query editor: Migrate to new form styling under feature toggle in [#249](https://github.com/grafana/grafana-iot-twinmaker-app/pull/249)
- Config editor: Migrate to new form styling under feature toggle in [#244](https://github.com/grafana/grafana-iot-twinmaker-app/pull/244)

## 1.9.3

- Upgrade IotAppKit dependency from 9.2.0 to 9.6.0
  - Support Auto Query and Tag Occlusion in Scene Viewer panel
  - Fix toggle playback mode functionality and reflect time range changes in Video Player panel
  - Minor bug fixes related to tags, Custom styled tags, overlay and synced Matterport tags
- Upgrade three-stdlib dependency from 2.17.3 to 2.23.9
- Upgrade fast-xml-parser dependency from to 4.2.5

## 1.9.2

- Bump go.opentelemetry.io/contrib/instrumentation/net/http/httptrace/otelhttptrace from 0.42.0 to 0.44.0 by @dependabot in https://github.com/grafana/grafana-iot-twinmaker-app/pull/237
- Fix imported Alarm Dashboard's filter value from string to struct by @fridgepoet in https://github.com/grafana/grafana-iot-twinmaker-app/pull/240
- Bump @babel/traverse from 7.22.15 to 7.23.2 by @dependabot in https://github.com/grafana/grafana-iot-twinmaker-app/pull/241
- Bump google.golang.org/grpc from 1.58.2 to 1.58.3 by @dependabot in https://github.com/grafana/grafana-iot-twinmaker-app/pull/242

## 1.9.1

- Support for custom style for tags in the Scene Viewer panel
- Other minor bug fixes in the Scene Viewer panel

## 1.9.0

- Support for new regions ap-south-1 (BOM), ap-northeast-1 (NRT), & ap-northeast-2 (ICN) in datasource
- Fix to allow custom cell types to display images
- Fix to load a scene with Matterport space in the scene viewer

## 1.8.1

- Wrap QueryEditor panel plugin in CustomScrollbar to fix scrolling behavior in [#223](https://github.com/grafana/grafana-iot-twinmaker-app/pull/223)

## 1.8.0

- Upgrade plugin dependencies to React 18 and iot-app-kit@7 in [#212](https://github.com/grafana/grafana-iot-twinmaker-app/pull/212)
- Update grafana-aws-sdk to v0.19.2

## 1.7.1

- Update @grafana/aws-sdk frontend package to fix a bug with a future feature called temporary credentials
- Fix 'invalid url' when endpoint is empty string

## 1.7.0

- Update grafana-aws-sdk to v0.19.1

## v1.6.3

- fix visibility of data overlays on parent objects
- add entity binding support
- fix raycast issues
- add support for selection events on data overlays

## v1.6.2

- Setting up sticky video controls for Video Player
- Error handling for Matterport scenes
- Auto collapse sidebar for Scene Viewer
- Fix usage of repeat template variables for Scene Viewer and Video Player panels
- Other minor bug fixes in Scene Viewer and Video Player panels

## 1.6.1

- Update grafana-aws-sdk version.
- Security: Upgrade Go in build process to 1.20.4
- Update grafana-plugin-sdk-go version to 0.161.0 to avoid a potential http header problem. https://github.com/grafana/athena-datasource/issues/233

## v1.6.0

- Launch Matterport integration in the Scene Viewer
- Support tag resize settings in the Scene Viewer
- Support data overlay widgets in the Scene Viewer

## v1.5.0

- Update backend dependencies

## v1.4.0

- Support for GovCloud region us-gov-west-1 (PDT) in datasource

## v1.3.2

- Fix tiles render issue in Scene Viewer

## v1.3.1

- Bug fixes in Scene Viewer and Alarm Configuration panel
- Support property display name in queries

## v1.3.0

- Launch Alarm Configuration Panel
- Launch Query Editor Panel
- Support querying Athena tabular connector through TwinMaker with Get Property Value
- Launch Scene Viewer features: camera view, scene hierarchy search, opacity shader, and sub-model selection
- Bug fixes in Scene Viewer and Video Player panels
- Upgraded Go AWS SDK
- The minimum Grafana version is now >=8.4

## v1.2.1

- Fix for pagination issue that lead to partial data on the dashboard
- Fix minor bugs with the Scene Viewer and Video Player panels

## v1.2.0

- Live time series history streaming
- Set max number of alarms to retrieve data for in the Get Alarms query
- Set propertyName using a template variable
- Avoid unnecessary panel refreshes on the dashboard
- Show Motion Indicator in the scene viewer
- Fixed Model Shader functionality in the scene viewer

## v1.1.2

- Increase the size and brightness of the tag selection graphic
- Color the outer circle to be blue for tags
- Make video tag consistent with other tags
- Black icon issue for tags in FireFox

## v1.1.1

- Fix bug in GetPropertyValue query to display multiple LIST property types
- Assume Role ARN is required to configure an IoT TwinMaker datasource
- Optimize alarm lookup

## v1.1.0

- Upgrade Go AWS SDK.
- Update aws-iot-twinmaker-grafana-utils package.
- Fix minor bugs with the datasource configuration page.

## v1.0.1

- Update aws-iot-twinmaker-grafana-utils package.
- Fix broken link on datasource configuration page.

## v1.0.0

- Initial release.
