# Changelog

## [1.0.0](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.82...v1.0.0) (2027-01-01)


### ⚠ BREAKING CHANGES

* broker_uptime_total is now broker_uptime_seconds_total, broker_messages_stored is removed (use broker_store_messages_count), and broker metrics are absent while the broker is disconnected.
* the exporter refuses to start if TLS is configured with a plaintext endpoint, or if a TLS boolean is neither true nor false.
* broker_clients_maximum_total is now broker_clients_maximum, and both metrics have the gauge type.

### Bug Fixes

* drop stale broker values and parse payloads correctly ([ef8cd75](https://github.com/d0ugal/mosquitto-exporter/commit/ef8cd75db80c8f44d1d9ed09b6b890c26ce4a7fc))
* export client total and maximum as gauges ([26ace9b](https://github.com/d0ugal/mosquitto-exporter/commit/26ace9bef47f1a57b8dc8bb4e259a415555592bc))
* never send credentials in plaintext when TLS is configured ([479fddd](https://github.com/d0ugal/mosquitto-exporter/commit/479fddd8242768bdf00bff919e7f0aa95a9b2123))
* Update module github.com/d0ugal/promexporter to v1.14.81 ([#737](https://github.com/d0ugal/mosquitto-exporter/issues/737)) ([dcefab7](https://github.com/d0ugal/mosquitto-exporter/commit/dcefab79646c613a7fe3bb8928316ea8a818875e))
* Update module github.com/gin-contrib/sse to v1.3.0 ([#730](https://github.com/d0ugal/mosquitto-exporter/issues/730)) ([c39bbf3](https://github.com/d0ugal/mosquitto-exporter/commit/c39bbf360e5c8bc830e35ccf4a3b0baaf5e8935e))

## [0.2.82](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.81...v0.2.82) (2026-12-30)


### Bug Fixes

* Update module github.com/cloudwego/base64x to v0.1.8 ([#728](https://github.com/d0ugal/mosquitto-exporter/issues/728)) ([a06dbbd](https://github.com/d0ugal/mosquitto-exporter/commit/a06dbbd436953eaa90af9cbfae152df16632ad67))

## [0.2.81](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.80...v0.2.81) (2026-12-29)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.80 ([#726](https://github.com/d0ugal/mosquitto-exporter/issues/726)) ([5c95b30](https://github.com/d0ugal/mosquitto-exporter/commit/5c95b3038d22422e4d4d2051d3f15069a21c0c08))

## [0.2.80](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.79...v0.2.80) (2026-12-28)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.79 ([#724](https://github.com/d0ugal/mosquitto-exporter/issues/724)) ([9379ef5](https://github.com/d0ugal/mosquitto-exporter/commit/9379ef5bad79cad0894cb96b057d4b34cc50c184))

## [0.2.79](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.78...v0.2.79) (2026-12-27)


### Bug Fixes

* Update module github.com/cenkalti/backoff/v7 to v7.1.5 ([#722](https://github.com/d0ugal/mosquitto-exporter/issues/722)) ([7e2b0d9](https://github.com/d0ugal/mosquitto-exporter/commit/7e2b0d99abc7b51a684e35922fe6c95db4672b5d))

## [0.2.78](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.77...v0.2.78) (2026-12-27)


### Bug Fixes

* Update module github.com/cenkalti/backoff/v7 to v7.1.4 ([#720](https://github.com/d0ugal/mosquitto-exporter/issues/720)) ([ef2f36b](https://github.com/d0ugal/mosquitto-exporter/commit/ef2f36ba26bfaf6b083456e7f9075d4add632a84))

## [0.2.77](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.76...v0.2.77) (2026-12-26)


### Bug Fixes

* Update module github.com/bytedance/gopkg to v0.2.0 ([#717](https://github.com/d0ugal/mosquitto-exporter/issues/717)) ([2576361](https://github.com/d0ugal/mosquitto-exporter/commit/25763616f1808a55b4cc9b376ab3902e88b68518))
* Update module github.com/cenkalti/backoff/v7 to v7.1.3 ([#716](https://github.com/d0ugal/mosquitto-exporter/issues/716)) ([5dd419c](https://github.com/d0ugal/mosquitto-exporter/commit/5dd419ca6f1bf06549a177c538062c519a8ac2e0))
* Update module github.com/gin-gonic/gin to v1.13.0 ([#719](https://github.com/d0ugal/mosquitto-exporter/issues/719)) ([9b77b5c](https://github.com/d0ugal/mosquitto-exporter/commit/9b77b5c672a2f53d71cd8646fc632cd6d4946f44))

## [0.2.76](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.75...v0.2.76) (2026-12-24)


### Bug Fixes

* Update module github.com/cenkalti/backoff/v7 to v7.1.1 ([#714](https://github.com/d0ugal/mosquitto-exporter/issues/714)) ([8b62625](https://github.com/d0ugal/mosquitto-exporter/commit/8b62625ecec4b3ed8dca8d53071df2a19528d03f))
* Update module github.com/grafana/pyroscope-go/godeltaprof to v0.1.13 ([#712](https://github.com/d0ugal/mosquitto-exporter/issues/712)) ([c22910a](https://github.com/d0ugal/mosquitto-exporter/commit/c22910af43f91595abfe8fd406337a139037e665))
* Update module github.com/prometheus/common to v0.75.0 ([#715](https://github.com/d0ugal/mosquitto-exporter/issues/715)) ([68d0171](https://github.com/d0ugal/mosquitto-exporter/commit/68d0171ed11a4912148c62fc887933f4f73840fa))

## [0.2.75](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.74...v0.2.75) (2026-12-23)


### Bug Fixes

* Update module github.com/pandatix/go-abnf to v0.6.0 ([#709](https://github.com/d0ugal/mosquitto-exporter/issues/709)) ([028de2f](https://github.com/d0ugal/mosquitto-exporter/commit/028de2ff078506954c6d285bdc4521d1121c9497))

## [0.2.74](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.73...v0.2.74) (2026-12-22)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 6871568 ([#704](https://github.com/d0ugal/mosquitto-exporter/issues/704)) ([605ef3f](https://github.com/d0ugal/mosquitto-exporter/commit/605ef3fb23a259fcb1392f3ddf83142611f3a92f))
* Update google.golang.org/genproto/googleapis/rpc digest to 6871568 ([#705](https://github.com/d0ugal/mosquitto-exporter/issues/705)) ([26e2cfa](https://github.com/d0ugal/mosquitto-exporter/commit/26e2cfaf75322b4a3677fcd24e949b29636e0f07))
* Update module github.com/cenkalti/backoff/v7 to v7.1.0 ([#706](https://github.com/d0ugal/mosquitto-exporter/issues/706)) ([5774245](https://github.com/d0ugal/mosquitto-exporter/commit/5774245ad4b993fb0c74756ed71e7d354273f4d9))
* Update module github.com/gabriel-vasile/mimetype to v1.4.17 ([#702](https://github.com/d0ugal/mosquitto-exporter/issues/702)) ([36f9c87](https://github.com/d0ugal/mosquitto-exporter/commit/36f9c872a553344fad199c4695461fb835fe41b1))
* Update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.35.0 ([#700](https://github.com/d0ugal/mosquitto-exporter/issues/700)) ([d2755d3](https://github.com/d0ugal/mosquitto-exporter/commit/d2755d3ec32b4190308316527d067bfbad37d183))
* Update module github.com/quic-go/quic-go to v0.67.0 ([#703](https://github.com/d0ugal/mosquitto-exporter/issues/703)) ([15de4e7](https://github.com/d0ugal/mosquitto-exporter/commit/15de4e7381fe86b73e08f26f2212b4dd297b1fcf))
* Update module golang.org/x/crypto to v0.62.0 ([#695](https://github.com/d0ugal/mosquitto-exporter/issues/695)) ([8e7802a](https://github.com/d0ugal/mosquitto-exporter/commit/8e7802a335aca8ce5e293df76624f807e241b5d6))

## [0.2.73](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.72...v0.2.73) (2026-12-15)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 5f09e1c ([#691](https://github.com/d0ugal/mosquitto-exporter/issues/691)) ([dbfd531](https://github.com/d0ugal/mosquitto-exporter/commit/dbfd5318f8435b953994b847abda7f6d4bf05b41))
* Update google.golang.org/genproto/googleapis/rpc digest to 5f09e1c ([#693](https://github.com/d0ugal/mosquitto-exporter/issues/693)) ([a358ab2](https://github.com/d0ugal/mosquitto-exporter/commit/a358ab2fe2192d04da72105847d04d0d6cae8de1))
* Update module github.com/klauspost/compress to v1.21.0 ([#694](https://github.com/d0ugal/mosquitto-exporter/issues/694)) ([45163b5](https://github.com/d0ugal/mosquitto-exporter/commit/45163b5bb701c0467db5c1a977f0bf263944a25f))

## [0.2.72](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.71...v0.2.72) (2026-12-11)


### Bug Fixes

* Update go toolchain directive to v1.27.5 ([#678](https://github.com/d0ugal/mosquitto-exporter/issues/678)) ([52a4f1e](https://github.com/d0ugal/mosquitto-exporter/commit/52a4f1e4dd1e9c13804ea8aa69e35475bb7adfe6))
* Update google.golang.org/genproto/googleapis/api digest to ec42e8b ([#675](https://github.com/d0ugal/mosquitto-exporter/issues/675)) ([a1b8f20](https://github.com/d0ugal/mosquitto-exporter/commit/a1b8f20ee5836680fc22dd06f409fc6c1908793f))
* Update google.golang.org/genproto/googleapis/rpc digest to ec42e8b ([#676](https://github.com/d0ugal/mosquitto-exporter/issues/676)) ([8da9e6f](https://github.com/d0ugal/mosquitto-exporter/commit/8da9e6f5156c70928f6d98e155c8bd00100b0448))
* Update module github.com/bytedance/sonic to v1.16.0 ([#672](https://github.com/d0ugal/mosquitto-exporter/issues/672)) ([f1309a1](https://github.com/d0ugal/mosquitto-exporter/commit/f1309a1abe54feabe4ce317f9ff3ef76611dd662))
* Update module go.mongodb.org/mongo-driver/v2 to v2.10.2 ([#681](https://github.com/d0ugal/mosquitto-exporter/issues/681)) ([6cc98fc](https://github.com/d0ugal/mosquitto-exporter/commit/6cc98fc87709112eab206f890a1e288f1b7c4299))
* Update module go.mongodb.org/mongo-driver/v2 to v2.11.0 ([#686](https://github.com/d0ugal/mosquitto-exporter/issues/686)) ([c111a63](https://github.com/d0ugal/mosquitto-exporter/commit/c111a63aefec83575e277ee3a215a5487374c17a))
* Update module go.opentelemetry.io/proto/otlp to v1.12.0 ([#683](https://github.com/d0ugal/mosquitto-exporter/issues/683)) ([96dce51](https://github.com/d0ugal/mosquitto-exporter/commit/96dce517d84ee07540de316dc7c56fe028447343))
* Update module golang.org/x/arch to v0.34.0 ([#684](https://github.com/d0ugal/mosquitto-exporter/issues/684)) ([5d2f144](https://github.com/d0ugal/mosquitto-exporter/commit/5d2f1447d9ee66f71c7b9d3cafb346d9fda328d1))
* Update module golang.org/x/crypto to v0.61.0 ([#685](https://github.com/d0ugal/mosquitto-exporter/issues/685)) ([99a8788](https://github.com/d0ugal/mosquitto-exporter/commit/99a87887f8d202a41694c2e448813d583e793074))
* Update module golang.org/x/net to v0.65.0 ([#687](https://github.com/d0ugal/mosquitto-exporter/issues/687)) ([0fe9e07](https://github.com/d0ugal/mosquitto-exporter/commit/0fe9e07f23b402c6e369f5154035607d0d0b414c))
* Update module google.golang.org/grpc to v1.85.1 ([#679](https://github.com/d0ugal/mosquitto-exporter/issues/679)) ([1c34f00](https://github.com/d0ugal/mosquitto-exporter/commit/1c34f00327b2fa35cfb19149c087cf89246d9608))
* Update module google.golang.org/grpc to v1.86.0 ([#689](https://github.com/d0ugal/mosquitto-exporter/issues/689)) ([fbdf79a](https://github.com/d0ugal/mosquitto-exporter/commit/fbdf79ae4fd779d345f69e978ff162221b72d941))

## [0.2.71](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.70...v0.2.71) (2026-12-08)


### Bug Fixes

* Update module golang.org/x/crypto to v0.60.0 ([#668](https://github.com/d0ugal/mosquitto-exporter/issues/668)) ([2e48c75](https://github.com/d0ugal/mosquitto-exporter/commit/2e48c753b35447b008e6bd0f67e1b6fa91f23767))
* Update opentelemetry-go-contrib monorepo to v0.73.0 ([#670](https://github.com/d0ugal/mosquitto-exporter/issues/670)) ([1fb4209](https://github.com/d0ugal/mosquitto-exporter/commit/1fb4209eeb767f9bc1776554ce30f6516f758a7a))

## [0.2.70](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.69...v0.2.70) (2026-12-04)


### Bug Fixes

* Update opentelemetry-go monorepo to v1.48.0 ([#665](https://github.com/d0ugal/mosquitto-exporter/issues/665)) ([6270456](https://github.com/d0ugal/mosquitto-exporter/commit/62704561de9d7b8eddcfc5dddbb2d30f366ec653))

## [0.2.69](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.68...v0.2.69) (2026-12-03)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 22e8acf ([#662](https://github.com/d0ugal/mosquitto-exporter/issues/662)) ([e7d4c12](https://github.com/d0ugal/mosquitto-exporter/commit/e7d4c12425a8a501b1d6839152a5b011f16e45f9))
* Update google.golang.org/genproto/googleapis/api digest to 28d205f ([#659](https://github.com/d0ugal/mosquitto-exporter/issues/659)) ([09c6b25](https://github.com/d0ugal/mosquitto-exporter/commit/09c6b2516932da5e944451f8fea3d2d7c937a945))
* Update google.golang.org/genproto/googleapis/rpc digest to 22e8acf ([#663](https://github.com/d0ugal/mosquitto-exporter/issues/663)) ([0582450](https://github.com/d0ugal/mosquitto-exporter/commit/0582450722b4cc00fc351718d94105ef943368a4))
* Update google.golang.org/genproto/googleapis/rpc digest to 28d205f ([#660](https://github.com/d0ugal/mosquitto-exporter/issues/660)) ([fe311eb](https://github.com/d0ugal/mosquitto-exporter/commit/fe311ebf98e0c213eb8ea9460b6065e82699a2cc))

## [0.2.68](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.67...v0.2.68) (2026-12-01)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/rpc digest to 828f6ef ([#656](https://github.com/d0ugal/mosquitto-exporter/issues/656)) ([99c1f61](https://github.com/d0ugal/mosquitto-exporter/commit/99c1f612dc0d9e7497f63799c6bdf2d564bb0ebe))

## [0.2.67](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.66...v0.2.67) (2026-12-01)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 828f6ef ([#655](https://github.com/d0ugal/mosquitto-exporter/issues/655)) ([ce507df](https://github.com/d0ugal/mosquitto-exporter/commit/ce507df1b10e0ac1b7c61c399aac667207b183c2))

## [0.2.66](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.65...v0.2.66) (2026-11-24)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 1e707ab ([#651](https://github.com/d0ugal/mosquitto-exporter/issues/651)) ([40c4bcd](https://github.com/d0ugal/mosquitto-exporter/commit/40c4bcdcd2d46ad733bd76bb99e2159fd08186b2))
* Update google.golang.org/genproto/googleapis/rpc digest to 1e707ab ([#652](https://github.com/d0ugal/mosquitto-exporter/issues/652)) ([69be338](https://github.com/d0ugal/mosquitto-exporter/commit/69be3382baaff459dc73ea32ed15263f8bb990cc))
* Update module github.com/d0ugal/promexporter to v1.14.78 ([#649](https://github.com/d0ugal/mosquitto-exporter/issues/649)) ([aa2aff0](https://github.com/d0ugal/mosquitto-exporter/commit/aa2aff0a4cb63043ade4ffc24f8ac6fcda268fd3))
* Update module github.com/eclipse/paho.mqtt.golang to v1.5.2 ([#654](https://github.com/d0ugal/mosquitto-exporter/issues/654)) ([d640b0d](https://github.com/d0ugal/mosquitto-exporter/commit/d640b0daaeab67dc2e6867d348240c27f37e2073))
* Update module github.com/klauspost/compress to v1.20.5 ([#647](https://github.com/d0ugal/mosquitto-exporter/issues/647)) ([2457693](https://github.com/d0ugal/mosquitto-exporter/commit/24576931e4e8c750273220300ec7339bdd2be63b))
* Update module github.com/quic-go/quic-go to v0.66.0 ([#653](https://github.com/d0ugal/mosquitto-exporter/issues/653)) ([359d463](https://github.com/d0ugal/mosquitto-exporter/commit/359d463deeb414b519b208cbd531f3fb83d5a89f))
* Update module go.opentelemetry.io/auto/sdk to v1.2.2 ([#650](https://github.com/d0ugal/mosquitto-exporter/issues/650)) ([7191fdc](https://github.com/d0ugal/mosquitto-exporter/commit/7191fdc5614a9247ddb4b0180ddc956d863705c7))

## [0.2.65](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.64...v0.2.65) (2026-11-19)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to c8830f6 ([#643](https://github.com/d0ugal/mosquitto-exporter/issues/643)) ([a92e66e](https://github.com/d0ugal/mosquitto-exporter/commit/a92e66e142cb75c0ec96c999238245b6af2c7d39))
* Update google.golang.org/genproto/googleapis/api digest to e6950dc ([#642](https://github.com/d0ugal/mosquitto-exporter/issues/642)) ([289e693](https://github.com/d0ugal/mosquitto-exporter/commit/289e6939b1061321f5ae7ae940760220872b1776))
* Update google.golang.org/genproto/googleapis/rpc digest to c8830f6 ([#644](https://github.com/d0ugal/mosquitto-exporter/issues/644)) ([ea7c385](https://github.com/d0ugal/mosquitto-exporter/commit/ea7c385e6a8eb4b1f18e348aeecf3b9bb1ec8005))
* Update module go.mongodb.org/mongo-driver/v2 to v2.10.1 ([#646](https://github.com/d0ugal/mosquitto-exporter/issues/646)) ([ea30186](https://github.com/d0ugal/mosquitto-exporter/commit/ea30186e93b20f15ae18bd901030f6474f3be46c))

## [0.2.64](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.63...v0.2.64) (2026-11-18)


### Bug Fixes

* Update module golang.org/x/net to v0.63.0 ([#640](https://github.com/d0ugal/mosquitto-exporter/issues/640)) ([9f6deef](https://github.com/d0ugal/mosquitto-exporter/commit/9f6deefbd695467c25b143b8a23e5c4967cec44c))

## [0.2.63](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.62...v0.2.63) (2026-11-17)


### Bug Fixes

* Update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.34.0 ([#638](https://github.com/d0ugal/mosquitto-exporter/issues/638)) ([dba9ac4](https://github.com/d0ugal/mosquitto-exporter/commit/dba9ac4037ff990143683194674ad842551fc496))

## [0.2.62](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.61...v0.2.62) (2026-11-17)


### Bug Fixes

* Update go toolchain directive to v1.27.4 ([#627](https://github.com/d0ugal/mosquitto-exporter/issues/627)) ([0ae37a2](https://github.com/d0ugal/mosquitto-exporter/commit/0ae37a22d65e7eee0687d3a61dd9ce282e150b82))
* Update google.golang.org/genproto/googleapis/api digest to fd2c768 ([#635](https://github.com/d0ugal/mosquitto-exporter/issues/635)) ([7308d29](https://github.com/d0ugal/mosquitto-exporter/commit/7308d29f250616982da0bf793c798f06e3f55a65))
* Update google.golang.org/genproto/googleapis/rpc digest to fd2c768 ([#636](https://github.com/d0ugal/mosquitto-exporter/issues/636)) ([64cb26c](https://github.com/d0ugal/mosquitto-exporter/commit/64cb26c1d37a3d33bbe4ebf976865c4a63c238a8))
* Update module github.com/d0ugal/promexporter to v1.14.76 ([#628](https://github.com/d0ugal/mosquitto-exporter/issues/628)) ([1c68808](https://github.com/d0ugal/mosquitto-exporter/commit/1c68808d3406cd85270aae127ca65a016ab0d24b))
* Update module github.com/d0ugal/promexporter to v1.14.77 ([#632](https://github.com/d0ugal/mosquitto-exporter/issues/632)) ([8686c70](https://github.com/d0ugal/mosquitto-exporter/commit/8686c707d407259862445774912e5c1167dfca3f))
* Update module github.com/grafana/pyroscope-go to v1.5.0 ([#629](https://github.com/d0ugal/mosquitto-exporter/issues/629)) ([5e1e717](https://github.com/d0ugal/mosquitto-exporter/commit/5e1e7173d91460251b345d27266aff959068af64))
* Update module github.com/prometheus/common to v0.74.0 ([#633](https://github.com/d0ugal/mosquitto-exporter/issues/633)) ([bfca206](https://github.com/d0ugal/mosquitto-exporter/commit/bfca2069446352f033be2131554c24b4a5b6d1e1))
* Update module golang.org/x/crypto to v0.59.0 ([#631](https://github.com/d0ugal/mosquitto-exporter/issues/631)) ([fe81914](https://github.com/d0ugal/mosquitto-exporter/commit/fe81914a6e99153f3b88665b2b6d080105a20814))
* Update module golang.org/x/sys to v0.50.0 ([#623](https://github.com/d0ugal/mosquitto-exporter/issues/623)) ([9686965](https://github.com/d0ugal/mosquitto-exporter/commit/96869652540ec8f7955997d931edd96218651674))
* Update module golang.org/x/text to v0.44.0 ([#624](https://github.com/d0ugal/mosquitto-exporter/issues/624)) ([19926a3](https://github.com/d0ugal/mosquitto-exporter/commit/19926a3bdc0cf95782c53fd7b681acd8250f348c))

## [0.2.61](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.60...v0.2.61) (2026-11-10)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 09e21b2 ([#620](https://github.com/d0ugal/mosquitto-exporter/issues/620)) ([165e2c0](https://github.com/d0ugal/mosquitto-exporter/commit/165e2c0cc32f67dad2f581084b4d3d4ea9afa798))
* Update google.golang.org/genproto/googleapis/rpc digest to 09e21b2 ([#621](https://github.com/d0ugal/mosquitto-exporter/issues/621)) ([686f0c9](https://github.com/d0ugal/mosquitto-exporter/commit/686f0c98de09c34bc6888bf6033798f431284b3c))
* Update module github.com/gin-contrib/sse to v1.2.1 ([#616](https://github.com/d0ugal/mosquitto-exporter/issues/616)) ([4633777](https://github.com/d0ugal/mosquitto-exporter/commit/4633777a4536843b65bf516972d3ac44b35f6cd9))
* Update module github.com/klauspost/compress to v1.20.4 ([#618](https://github.com/d0ugal/mosquitto-exporter/issues/618)) ([a1157c6](https://github.com/d0ugal/mosquitto-exporter/commit/a1157c6158a4f7718ec9b054c50f01abcdba0ede))
* Update module go.mongodb.org/mongo-driver/v2 to v2.10.0 ([#614](https://github.com/d0ugal/mosquitto-exporter/issues/614)) ([606e9c0](https://github.com/d0ugal/mosquitto-exporter/commit/606e9c0cb3791a7f23250ed302aae7df1eb5e0db))
* Update module golang.org/x/arch to v0.33.0 ([#619](https://github.com/d0ugal/mosquitto-exporter/issues/619)) ([b7e8298](https://github.com/d0ugal/mosquitto-exporter/commit/b7e82983bde362585f11bb103264a8b095dce33d))
* Update module golang.org/x/sync to v0.25.0 ([#622](https://github.com/d0ugal/mosquitto-exporter/issues/622)) ([4fbb3f5](https://github.com/d0ugal/mosquitto-exporter/commit/4fbb3f5a19cc7d313079330811d3569a5d81808c))

## [0.2.60](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.59...v0.2.60) (2026-11-06)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to d1e00e9 ([#608](https://github.com/d0ugal/mosquitto-exporter/issues/608)) ([211f22b](https://github.com/d0ugal/mosquitto-exporter/commit/211f22bf4dbda661f5072ed53c6174bb8a826464))
* Update google.golang.org/genproto/googleapis/rpc digest to d1e00e9 ([#609](https://github.com/d0ugal/mosquitto-exporter/issues/609)) ([ac08f1f](https://github.com/d0ugal/mosquitto-exporter/commit/ac08f1f61788067352cbf5d3b2a65c8d3e7831e3))
* Update module github.com/klauspost/cpuid/v2 to v2.4.2 ([#605](https://github.com/d0ugal/mosquitto-exporter/issues/605)) ([aa083ef](https://github.com/d0ugal/mosquitto-exporter/commit/aa083efa647772744f688499819182a52c1e8156))
* Update module go.mongodb.org/mongo-driver/v2 to v2.9.3 ([#607](https://github.com/d0ugal/mosquitto-exporter/issues/607)) ([60e53a6](https://github.com/d0ugal/mosquitto-exporter/commit/60e53a6da604d7a9d65d7241400bc6202b868ea7))

## [0.2.59](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.58...v0.2.59) (2026-11-03)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.75 ([#602](https://github.com/d0ugal/mosquitto-exporter/issues/602)) ([2a02bf0](https://github.com/d0ugal/mosquitto-exporter/commit/2a02bf081ac1da89d0031f20fec194d297479a1d))
* Update module github.com/gin-contrib/sse to v1.2.0 ([#600](https://github.com/d0ugal/mosquitto-exporter/issues/600)) ([86830bd](https://github.com/d0ugal/mosquitto-exporter/commit/86830bdc05e802a1f95e2272834bd8c651ba4d90))
* Update module github.com/go-playground/validator/v10 to v10.30.6 ([#603](https://github.com/d0ugal/mosquitto-exporter/issues/603)) ([eaf42ed](https://github.com/d0ugal/mosquitto-exporter/commit/eaf42ed39f677457b18abdc9aa792fbd6dea1050))
* Update module github.com/goccy/go-json to v0.12.0 ([#596](https://github.com/d0ugal/mosquitto-exporter/issues/596)) ([9748994](https://github.com/d0ugal/mosquitto-exporter/commit/97489942c92c3f5c1086681c41a8dc31b230315f))
* Update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.33.0 ([#590](https://github.com/d0ugal/mosquitto-exporter/issues/590)) ([2c5f4ee](https://github.com/d0ugal/mosquitto-exporter/commit/2c5f4eee9df8a99a0c58b517fa99abe052d71548))
* Update module github.com/hashicorp/go-uuid to v1.0.4 ([#595](https://github.com/d0ugal/mosquitto-exporter/issues/595)) ([8ef36d6](https://github.com/d0ugal/mosquitto-exporter/commit/8ef36d68bf08aa89209e2b31b10c4948cbb8b2f0))
* Update module github.com/pandatix/go-abnf to v0.5.3 ([#597](https://github.com/d0ugal/mosquitto-exporter/issues/597)) ([0eb659c](https://github.com/d0ugal/mosquitto-exporter/commit/0eb659cfd089f495e3f6d93c2b34e30732bf2c15))
* Update module github.com/pandatix/go-abnf to v0.5.4 ([#599](https://github.com/d0ugal/mosquitto-exporter/issues/599)) ([38feebc](https://github.com/d0ugal/mosquitto-exporter/commit/38feebc2c227529e29b787d9b498f14ab6972213))
* Update module github.com/pandatix/go-abnf to v0.5.5 ([#601](https://github.com/d0ugal/mosquitto-exporter/issues/601)) ([8425a32](https://github.com/d0ugal/mosquitto-exporter/commit/8425a3226a6375a5d47b972918b5fd3961e04826))
* Update module github.com/prometheus/common to v0.73.0 ([#594](https://github.com/d0ugal/mosquitto-exporter/issues/594)) ([e090d1e](https://github.com/d0ugal/mosquitto-exporter/commit/e090d1e72dd60549c238bba5e9062b5b89e60739))
* Update module github.com/prometheus/common to v0.73.1 ([#598](https://github.com/d0ugal/mosquitto-exporter/issues/598)) ([3c8e746](https://github.com/d0ugal/mosquitto-exporter/commit/3c8e74606acebe6b41df8b608bfc1f4ddb2352ec))
* Update module github.com/quic-go/quic-go to v0.65.0 ([#604](https://github.com/d0ugal/mosquitto-exporter/issues/604)) ([6980e80](https://github.com/d0ugal/mosquitto-exporter/commit/6980e805cac9fa2b8c103ad6e65128d592d5c06c))
* Update module golang.org/x/net to v0.62.0 ([#593](https://github.com/d0ugal/mosquitto-exporter/issues/593)) ([e000ee6](https://github.com/d0ugal/mosquitto-exporter/commit/e000ee67b8654d384ed90492620768681ecff08f))
* Update module google.golang.org/grpc to v1.85.0 ([#591](https://github.com/d0ugal/mosquitto-exporter/issues/591)) ([03aaa0a](https://github.com/d0ugal/mosquitto-exporter/commit/03aaa0aacdbd270df4e66ba0e569a1afef2441d8))

## [0.2.58](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.57...v0.2.58) (2026-10-27)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 2ffab32 ([#586](https://github.com/d0ugal/mosquitto-exporter/issues/586)) ([f934e09](https://github.com/d0ugal/mosquitto-exporter/commit/f934e091b7d25cdd2fe0b345827d5d0d98972971))
* Update google.golang.org/genproto/googleapis/rpc digest to 2ffab32 ([#587](https://github.com/d0ugal/mosquitto-exporter/issues/587)) ([e94825e](https://github.com/d0ugal/mosquitto-exporter/commit/e94825e9b3b540882fdcc50d7e39feedf4c5ec75))
* Update module github.com/bytedance/sonic to v1.15.5 ([#589](https://github.com/d0ugal/mosquitto-exporter/issues/589)) ([82a459c](https://github.com/d0ugal/mosquitto-exporter/commit/82a459c1f2531b0681c6643cfa537947ef489bc0))
* Update module github.com/d0ugal/promexporter to v1.14.74 ([#584](https://github.com/d0ugal/mosquitto-exporter/issues/584)) ([5ac0621](https://github.com/d0ugal/mosquitto-exporter/commit/5ac0621d065146e32d7d82126174f0aebcf2a653))

## [0.2.57](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.56...v0.2.57) (2026-10-23)


### Bug Fixes

* Update go toolchain directive to v1.27.3 ([#573](https://github.com/d0ugal/mosquitto-exporter/issues/573)) ([805dea1](https://github.com/d0ugal/mosquitto-exporter/commit/805dea11c5f3eeb2ba9ac29cfdb68c3af19d4675))
* Update google.golang.org/genproto/googleapis/api digest to ce908d2 ([#569](https://github.com/d0ugal/mosquitto-exporter/issues/569)) ([762384f](https://github.com/d0ugal/mosquitto-exporter/commit/762384fb14306166171e0654367524c8c6bc1046))
* Update google.golang.org/genproto/googleapis/rpc digest to ce908d2 ([#570](https://github.com/d0ugal/mosquitto-exporter/issues/570)) ([4c9c1a2](https://github.com/d0ugal/mosquitto-exporter/commit/4c9c1a23edabb733ee5ac7211552574dd64180ee))
* Update module github.com/bytedance/sonic/loader to v0.5.3 ([#576](https://github.com/d0ugal/mosquitto-exporter/issues/576)) ([a37e8db](https://github.com/d0ugal/mosquitto-exporter/commit/a37e8dbc4d0bfb694b29cec61c63949825377f6e))
* Update module github.com/d0ugal/promexporter to v1.14.73 ([#574](https://github.com/d0ugal/mosquitto-exporter/issues/574)) ([4620166](https://github.com/d0ugal/mosquitto-exporter/commit/462016602e3806dcda6e599cc93c473ee7ae17fd))
* Update module github.com/prometheus/procfs to v0.23.0 ([#582](https://github.com/d0ugal/mosquitto-exporter/issues/582)) ([3645cd3](https://github.com/d0ugal/mosquitto-exporter/commit/3645cd3fcd0a2a752d15157679aab8dbbf32b15c))
* Update module github.com/quic-go/quic-go to v0.64.1 ([#575](https://github.com/d0ugal/mosquitto-exporter/issues/575)) ([0b5e91d](https://github.com/d0ugal/mosquitto-exporter/commit/0b5e91de7e4a87f441200f70d0caae2f18f121b3))

## [0.2.56](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.55...v0.2.56) (2026-10-17)


### Bug Fixes

* Update module github.com/gabriel-vasile/mimetype to v1.4.16 ([#568](https://github.com/d0ugal/mosquitto-exporter/issues/568)) ([f7ebd24](https://github.com/d0ugal/mosquitto-exporter/commit/f7ebd24c63cc8a74186675086a7f51bcaa338ad8))
* Update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.32.0 ([#563](https://github.com/d0ugal/mosquitto-exporter/issues/563)) ([ffee46b](https://github.com/d0ugal/mosquitto-exporter/commit/ffee46b33ce6500b815cd9888f63fd567607c9b6))
* Update module github.com/klauspost/cpuid/v2 to v2.4.1 ([#566](https://github.com/d0ugal/mosquitto-exporter/issues/566)) ([3b114bf](https://github.com/d0ugal/mosquitto-exporter/commit/3b114bf787743f255699687993c5e2f9300ce838))
* Update module github.com/quic-go/quic-go to v0.64.0 ([#565](https://github.com/d0ugal/mosquitto-exporter/issues/565)) ([aca59f6](https://github.com/d0ugal/mosquitto-exporter/commit/aca59f63a7bcb95b60a1f87d43e1ce4847b76094))

## [0.2.55](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.54...v0.2.55) (2026-10-14)


### Bug Fixes

* decode YAML mosquitto.password into SensitiveString ([c0a2fe4](https://github.com/d0ugal/mosquitto-exporter/commit/c0a2fe42c81a66455c63e964feb0b56d90ded0a5))
* Update go toolchain directive to v1.27.2 ([#545](https://github.com/d0ugal/mosquitto-exporter/issues/545)) ([5192bb6](https://github.com/d0ugal/mosquitto-exporter/commit/5192bb651575e4f845b103213be4083710ab9ba4))
* Update google.golang.org/genproto/googleapis/api digest to 4341edf ([#557](https://github.com/d0ugal/mosquitto-exporter/issues/557)) ([17156de](https://github.com/d0ugal/mosquitto-exporter/commit/17156de1f9f9ba5a0f96f9e42379f9e36eeadb78))
* Update google.golang.org/genproto/googleapis/rpc digest to 4341edf ([#558](https://github.com/d0ugal/mosquitto-exporter/issues/558)) ([c834c28](https://github.com/d0ugal/mosquitto-exporter/commit/c834c28576526022dc49423a60f3dc1b57851240))
* Update module github.com/d0ugal/promexporter to v1.14.72 ([#562](https://github.com/d0ugal/mosquitto-exporter/issues/562)) ([6e2fc5f](https://github.com/d0ugal/mosquitto-exporter/commit/6e2fc5f7b5099086ff873bf160500b7af8a15516))
* Update module github.com/klauspost/compress to v1.20.3 ([#556](https://github.com/d0ugal/mosquitto-exporter/issues/556)) ([897fc31](https://github.com/d0ugal/mosquitto-exporter/commit/897fc317f965568d8ba594198e555aefa65e23aa))
* Update module github.com/prometheus/client_golang to v1.25.0 ([#542](https://github.com/d0ugal/mosquitto-exporter/issues/542)) ([134fb1e](https://github.com/d0ugal/mosquitto-exporter/commit/134fb1eb491c06be6c523315a685e687c56365a5))
* Update module github.com/prometheus/common to v0.72.1 ([#555](https://github.com/d0ugal/mosquitto-exporter/issues/555)) ([ef43971](https://github.com/d0ugal/mosquitto-exporter/commit/ef43971d94e213b13e1e0bf9e8b2b69d5b68e0dc))
* Update module golang.org/x/arch to v0.32.0 ([#548](https://github.com/d0ugal/mosquitto-exporter/issues/548)) ([de75214](https://github.com/d0ugal/mosquitto-exporter/commit/de7521451a08d51a5d110f17bb64509dde2a35c4))
* Update module golang.org/x/crypto to v0.58.0 ([#550](https://github.com/d0ugal/mosquitto-exporter/issues/550)) ([54abde8](https://github.com/d0ugal/mosquitto-exporter/commit/54abde8d845a4573195a2bc286cc6b7dd4db78b0))
* Update module golang.org/x/net to v0.60.0 ([#546](https://github.com/d0ugal/mosquitto-exporter/issues/546)) ([818e656](https://github.com/d0ugal/mosquitto-exporter/commit/818e6564a3b9983bd6b6502cfb908c8b93206062))
* Update module golang.org/x/net to v0.61.0 ([#552](https://github.com/d0ugal/mosquitto-exporter/issues/552)) ([f6d02ac](https://github.com/d0ugal/mosquitto-exporter/commit/f6d02ac194207a962ede5a227b7ba7feb2531c10))
* Update module golang.org/x/sync to v0.24.0 ([#549](https://github.com/d0ugal/mosquitto-exporter/issues/549)) ([98e4648](https://github.com/d0ugal/mosquitto-exporter/commit/98e46489e8595b6ee6cfe21f68b395a0a3a6345c))
* Update module golang.org/x/sys to v0.49.0 ([#551](https://github.com/d0ugal/mosquitto-exporter/issues/551)) ([7c37d5a](https://github.com/d0ugal/mosquitto-exporter/commit/7c37d5a874df27a77213a7327937d5cd3ed0f155))
* Update module golang.org/x/text to v0.43.0 ([#553](https://github.com/d0ugal/mosquitto-exporter/issues/553)) ([3829e0d](https://github.com/d0ugal/mosquitto-exporter/commit/3829e0d4a74ba1598087edb430bd0edf307acfd1))
* use upstream SensitiveString YAML support (promexporter v1.14.72) ([50d6d7f](https://github.com/d0ugal/mosquitto-exporter/commit/50d6d7f03a1d0ccc9c420c09d40b4540ac4bbb23))

## [0.2.54](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.53...v0.2.54) (2026-10-07)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to fad4113 ([#537](https://github.com/d0ugal/mosquitto-exporter/issues/537)) ([b7a1ac5](https://github.com/d0ugal/mosquitto-exporter/commit/b7a1ac5ac1db5d40b529afd988e7e62352b34387))
* Update google.golang.org/genproto/googleapis/rpc digest to fad4113 ([#538](https://github.com/d0ugal/mosquitto-exporter/issues/538)) ([ab31494](https://github.com/d0ugal/mosquitto-exporter/commit/ab31494c404f8410494c6c486687732eb0f59e18))
* Update module go.mongodb.org/mongo-driver/v2 to v2.9.2 ([#540](https://github.com/d0ugal/mosquitto-exporter/issues/540)) ([3f25596](https://github.com/d0ugal/mosquitto-exporter/commit/3f255968650ed960a6893bd5928a5cfff6e0fbc9))

## [0.2.53](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.52...v0.2.53) (2026-10-02)


### Bug Fixes

* add missing yaml inline tag for embedded BaseConfig ([#512](https://github.com/d0ugal/mosquitto-exporter/issues/512)) ([52f4ca4](https://github.com/d0ugal/mosquitto-exporter/commit/52f4ca4e65b879aaa123b9605bcc4fa6785fdc94))
* Update module github.com/d0ugal/promexporter to v1.14.70 ([#531](https://github.com/d0ugal/mosquitto-exporter/issues/531)) ([373539b](https://github.com/d0ugal/mosquitto-exporter/commit/373539b7cc1390129bd4b1cabef271c4a0510ee8))
* Update module github.com/d0ugal/promexporter to v1.14.71 ([#535](https://github.com/d0ugal/mosquitto-exporter/issues/535)) ([7953b62](https://github.com/d0ugal/mosquitto-exporter/commit/7953b6275ebbbd9e40045b14bd78a836123b76f2))
* Update module github.com/goccy/go-json to v0.11.2 ([#529](https://github.com/d0ugal/mosquitto-exporter/issues/529)) ([9c8b020](https://github.com/d0ugal/mosquitto-exporter/commit/9c8b020af74951c238b952a3374176b08ea80fe3))
* Update module github.com/grafana/pyroscope-go to v1.4.3 ([#532](https://github.com/d0ugal/mosquitto-exporter/issues/532)) ([5811fbe](https://github.com/d0ugal/mosquitto-exporter/commit/5811fbe58be4604f38693dac24285a9e2796381d))
* Update module go.opentelemetry.io/proto/otlp to v1.11.1 ([#533](https://github.com/d0ugal/mosquitto-exporter/issues/533)) ([46e348c](https://github.com/d0ugal/mosquitto-exporter/commit/46e348c9f11876cafac3124cd2d1ea2e64f3fbab))
* Update opentelemetry-go monorepo to v1.47.0 ([#534](https://github.com/d0ugal/mosquitto-exporter/issues/534)) ([747cc05](https://github.com/d0ugal/mosquitto-exporter/commit/747cc056d78596c9392dc5444196d0586629f052))
* Update opentelemetry-go-contrib monorepo to v0.72.0 ([#536](https://github.com/d0ugal/mosquitto-exporter/issues/536)) ([0c4c2a1](https://github.com/d0ugal/mosquitto-exporter/commit/0c4c2a1ea6a01294af70bb215c88d2a04f14f37c))

## [0.2.52](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.51...v0.2.52) (2026-09-29)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 8a89bd6 ([#526](https://github.com/d0ugal/mosquitto-exporter/issues/526)) ([a880a87](https://github.com/d0ugal/mosquitto-exporter/commit/a880a87d362cd053404d8fb5ebee4450f7143f8b))
* Update google.golang.org/genproto/googleapis/rpc digest to 8a89bd6 ([#528](https://github.com/d0ugal/mosquitto-exporter/issues/528)) ([9cd83c6](https://github.com/d0ugal/mosquitto-exporter/commit/9cd83c6dc0b67c1ae07068558d462bd09f430e52))
* Update module github.com/go-playground/locales to v0.14.2 ([#525](https://github.com/d0ugal/mosquitto-exporter/issues/525)) ([c2f7b44](https://github.com/d0ugal/mosquitto-exporter/commit/c2f7b44c19003545b54335e91f99587f6be820d4))
* Update module github.com/goccy/go-json to v0.11.0 ([#523](https://github.com/d0ugal/mosquitto-exporter/issues/523)) ([413bb3f](https://github.com/d0ugal/mosquitto-exporter/commit/413bb3f6dfd7d7b5e85212940c22315147831922))
* Update module github.com/goccy/go-json to v0.11.1 ([#524](https://github.com/d0ugal/mosquitto-exporter/issues/524)) ([ea952f1](https://github.com/d0ugal/mosquitto-exporter/commit/ea952f166430f3a774c5267f8b0eab2463ab55e8))
* Update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.31.0 ([#522](https://github.com/d0ugal/mosquitto-exporter/issues/522)) ([6b08f44](https://github.com/d0ugal/mosquitto-exporter/commit/6b08f44e1437bc8520a9e88315ed0b9f09b1b1b8))
* Update module github.com/klauspost/compress to v1.20.1 ([#520](https://github.com/d0ugal/mosquitto-exporter/issues/520)) ([1c10755](https://github.com/d0ugal/mosquitto-exporter/commit/1c1075543a7897cf785a9653a4edfe0e9feeb4c5))
* Update module github.com/prometheus/common to v0.72.0 ([#527](https://github.com/d0ugal/mosquitto-exporter/issues/527)) ([59acd2c](https://github.com/d0ugal/mosquitto-exporter/commit/59acd2c1334a9fd5a4f1e037600cc45847f5e81e))
* Update module google.golang.org/grpc to v1.84.0 ([#508](https://github.com/d0ugal/mosquitto-exporter/issues/508)) ([6589f12](https://github.com/d0ugal/mosquitto-exporter/commit/6589f12fea7b87f1c69127cc21b4d0d3b65afab0))

## [0.2.51](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.50...v0.2.51) (2026-09-22)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to b142276 ([#516](https://github.com/d0ugal/mosquitto-exporter/issues/516)) ([f5a642b](https://github.com/d0ugal/mosquitto-exporter/commit/f5a642b85b7ae6b9baf5224a98aa7c59ce386587))
* Update google.golang.org/genproto/googleapis/api digest to cecb647 ([#510](https://github.com/d0ugal/mosquitto-exporter/issues/510)) ([bf5b53b](https://github.com/d0ugal/mosquitto-exporter/commit/bf5b53b9c985745b732b78209505df288159c4d2))
* Update google.golang.org/genproto/googleapis/api digest to eeb232e ([#503](https://github.com/d0ugal/mosquitto-exporter/issues/503)) ([1523f0d](https://github.com/d0ugal/mosquitto-exporter/commit/1523f0d45e8e8b6c0c6a57494943f1f6d24d1997))
* Update google.golang.org/genproto/googleapis/rpc digest to b142276 ([#517](https://github.com/d0ugal/mosquitto-exporter/issues/517)) ([7f25d62](https://github.com/d0ugal/mosquitto-exporter/commit/7f25d62215abb197d322c713811d50f9943f211c))
* Update google.golang.org/genproto/googleapis/rpc digest to cecb647 ([#511](https://github.com/d0ugal/mosquitto-exporter/issues/511)) ([2020ad0](https://github.com/d0ugal/mosquitto-exporter/commit/2020ad0b155e311f4eff25a495f0efa795b3f9c9))
* Update google.golang.org/genproto/googleapis/rpc digest to eeb232e ([#506](https://github.com/d0ugal/mosquitto-exporter/issues/506)) ([24e9412](https://github.com/d0ugal/mosquitto-exporter/commit/24e9412bd52eb53a7800545c5832a916674498a2))
* Update module github.com/go-playground/universal-translator to v0.18.2 ([#513](https://github.com/d0ugal/mosquitto-exporter/issues/513)) ([123e7a8](https://github.com/d0ugal/mosquitto-exporter/commit/123e7a85e930c0c3081508ac858c36e960d8d177))
* Update module github.com/go-playground/validator/v10 to v10.30.5 ([#514](https://github.com/d0ugal/mosquitto-exporter/issues/514)) ([18d77f5](https://github.com/d0ugal/mosquitto-exporter/commit/18d77f5ad3f70e876bcd77736bc8e7fc9746d1a9))
* Update module github.com/quic-go/quic-go to v0.63.0 ([#518](https://github.com/d0ugal/mosquitto-exporter/issues/518)) ([2245a40](https://github.com/d0ugal/mosquitto-exporter/commit/2245a40f58b9d00339f81c32d6802f5eccba49dc))

## [0.2.50](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.49...v0.2.50) (2026-09-12)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to f61a6ca ([#495](https://github.com/d0ugal/mosquitto-exporter/issues/495)) ([e7115f5](https://github.com/d0ugal/mosquitto-exporter/commit/e7115f5bae58ef4f4a9ed2c7dd239965186455c9))
* Update google.golang.org/genproto/googleapis/api digest to f8649dd ([#484](https://github.com/d0ugal/mosquitto-exporter/issues/484)) ([b11d0c7](https://github.com/d0ugal/mosquitto-exporter/commit/b11d0c7c7fc5b212792ad8a58a50307bcb410b46))
* Update google.golang.org/genproto/googleapis/rpc digest to f61a6ca ([#496](https://github.com/d0ugal/mosquitto-exporter/issues/496)) ([7e54b37](https://github.com/d0ugal/mosquitto-exporter/commit/7e54b37108e33e3bd057753fcd47f29010bc3d29))
* Update google.golang.org/genproto/googleapis/rpc digest to f8649dd ([#485](https://github.com/d0ugal/mosquitto-exporter/issues/485)) ([2a4406f](https://github.com/d0ugal/mosquitto-exporter/commit/2a4406f298d81fab06a834b70c8fe988b543be18))
* Update module github.com/bytedance/sonic to v1.15.4 ([#494](https://github.com/d0ugal/mosquitto-exporter/issues/494)) ([23ab1d6](https://github.com/d0ugal/mosquitto-exporter/commit/23ab1d66ac05b2c4a787780ca52c7731de8a1e6c))
* Update module go.mongodb.org/mongo-driver/v2 to v2.9.1 ([#493](https://github.com/d0ugal/mosquitto-exporter/issues/493)) ([7cc5ad7](https://github.com/d0ugal/mosquitto-exporter/commit/7cc5ad730b8f94535ef5ad7cacb1fcd26aac97ed))
* Update module golang.org/x/arch to v0.31.0 ([#487](https://github.com/d0ugal/mosquitto-exporter/issues/487)) ([2f5d474](https://github.com/d0ugal/mosquitto-exporter/commit/2f5d474917b3e49c0c0918aeb12cd3983a46b1d6))
* Update module golang.org/x/crypto to v0.57.0 ([#491](https://github.com/d0ugal/mosquitto-exporter/issues/491)) ([e867d77](https://github.com/d0ugal/mosquitto-exporter/commit/e867d7752c68db12f252155f23105ae23c833217))
* Update module golang.org/x/net to v0.59.0 ([#492](https://github.com/d0ugal/mosquitto-exporter/issues/492)) ([02c45d6](https://github.com/d0ugal/mosquitto-exporter/commit/02c45d6d25ff141b0e5578adebd0d98fd46563af))
* Update module golang.org/x/sync to v0.23.0 ([#488](https://github.com/d0ugal/mosquitto-exporter/issues/488)) ([9a4cf54](https://github.com/d0ugal/mosquitto-exporter/commit/9a4cf542a892150d31f5211035acf4efdbd58258))
* Update module golang.org/x/sys to v0.48.0 ([#489](https://github.com/d0ugal/mosquitto-exporter/issues/489)) ([6c1fbbc](https://github.com/d0ugal/mosquitto-exporter/commit/6c1fbbc72b5b9dd6a4abdc121da5a0a284c435d7))
* Update module golang.org/x/text to v0.42.0 ([#490](https://github.com/d0ugal/mosquitto-exporter/issues/490)) ([8dde82d](https://github.com/d0ugal/mosquitto-exporter/commit/8dde82dc90e9704349bdd1ecf9147df52224e3b9))

## [0.2.49](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.48...v0.2.49) (2026-09-05)


### Bug Fixes

* Update go toolchain directive to v1.26.6 ([#441](https://github.com/d0ugal/mosquitto-exporter/issues/441)) ([4b5c38f](https://github.com/d0ugal/mosquitto-exporter/commit/4b5c38fcc1e090ba7cc2bdb888ee1464bc9092c4))
* Update go toolchain directive to v1.27.0 ([#455](https://github.com/d0ugal/mosquitto-exporter/issues/455)) ([f52ccb1](https://github.com/d0ugal/mosquitto-exporter/commit/f52ccb16b5294c1e23d4f1d28093afa376226eee))
* Update go toolchain directive to v1.27.1 ([#472](https://github.com/d0ugal/mosquitto-exporter/issues/472)) ([c4535bf](https://github.com/d0ugal/mosquitto-exporter/commit/c4535bff97d075b7a95a5ee5d53fef0406539ad4))
* Update google.golang.org/genproto/googleapis/api digest to 08b0e42 ([#451](https://github.com/d0ugal/mosquitto-exporter/issues/451)) ([0eaa426](https://github.com/d0ugal/mosquitto-exporter/commit/0eaa42648c20ef8496d54e3b604a40df12e9f9cc))
* Update google.golang.org/genproto/googleapis/api digest to 18b4a75 ([#470](https://github.com/d0ugal/mosquitto-exporter/issues/470)) ([c41f458](https://github.com/d0ugal/mosquitto-exporter/commit/c41f4585b1f7a2b39d8702cc21bac3266a55f707))
* Update google.golang.org/genproto/googleapis/api digest to 1b09341 ([#447](https://github.com/d0ugal/mosquitto-exporter/issues/447)) ([fcf419e](https://github.com/d0ugal/mosquitto-exporter/commit/fcf419ee0ed126f65c6fc605746620241118cfd0))
* Update google.golang.org/genproto/googleapis/api digest to ac3dfec ([#446](https://github.com/d0ugal/mosquitto-exporter/issues/446)) ([92a9686](https://github.com/d0ugal/mosquitto-exporter/commit/92a9686b9e2af30154683a279335485e88cab815))
* Update google.golang.org/genproto/googleapis/api digest to b1c236e ([#479](https://github.com/d0ugal/mosquitto-exporter/issues/479)) ([c8ba702](https://github.com/d0ugal/mosquitto-exporter/commit/c8ba702d04b5455b07abd2e082c5b1910c57e689))
* Update google.golang.org/genproto/googleapis/api digest to da73d73 ([#459](https://github.com/d0ugal/mosquitto-exporter/issues/459)) ([a5ea53c](https://github.com/d0ugal/mosquitto-exporter/commit/a5ea53ce6b214eca57d44a701ac2e8a92d2d4bb6))
* Update google.golang.org/genproto/googleapis/rpc digest to 08b0e42 ([#452](https://github.com/d0ugal/mosquitto-exporter/issues/452)) ([4449928](https://github.com/d0ugal/mosquitto-exporter/commit/44499282cc56e03c085a1419ed9824a7c02c80c9))
* Update google.golang.org/genproto/googleapis/rpc digest to 18b4a75 ([#471](https://github.com/d0ugal/mosquitto-exporter/issues/471)) ([8ba00e9](https://github.com/d0ugal/mosquitto-exporter/commit/8ba00e92c6831e98464a8faec5769c8585d8cd59))
* Update google.golang.org/genproto/googleapis/rpc digest to 1b09341 ([#448](https://github.com/d0ugal/mosquitto-exporter/issues/448)) ([0de56eb](https://github.com/d0ugal/mosquitto-exporter/commit/0de56eb2d664a4ff864e0e00fcfc0508221c3c72))
* Update google.golang.org/genproto/googleapis/rpc digest to ac3dfec ([#445](https://github.com/d0ugal/mosquitto-exporter/issues/445)) ([4e8d184](https://github.com/d0ugal/mosquitto-exporter/commit/4e8d184f5079093ebd695a2d2fecb4ad5b2f7da8))
* Update google.golang.org/genproto/googleapis/rpc digest to b1c236e ([#480](https://github.com/d0ugal/mosquitto-exporter/issues/480)) ([f19f997](https://github.com/d0ugal/mosquitto-exporter/commit/f19f9974d690d5dd7b4cc39473ea0667eddb1d24))
* Update google.golang.org/genproto/googleapis/rpc digest to d0f1323 ([#481](https://github.com/d0ugal/mosquitto-exporter/issues/481)) ([cbd1b6d](https://github.com/d0ugal/mosquitto-exporter/commit/cbd1b6d85274b3ce7868f8177f2aaae17bdee2d7))
* Update google.golang.org/genproto/googleapis/rpc digest to da73d73 ([#460](https://github.com/d0ugal/mosquitto-exporter/issues/460)) ([0b1bdb3](https://github.com/d0ugal/mosquitto-exporter/commit/0b1bdb39d15f26cda323a30ab4522d90add11483))
* Update module github.com/bytedance/sonic to v1.15.3 ([#462](https://github.com/d0ugal/mosquitto-exporter/issues/462)) ([6f2d355](https://github.com/d0ugal/mosquitto-exporter/commit/6f2d35577b589ed342dda2b76d85a30811f98dc8))
* Update module github.com/d0ugal/promexporter to v1.14.69 ([#438](https://github.com/d0ugal/mosquitto-exporter/issues/438)) ([ca9f327](https://github.com/d0ugal/mosquitto-exporter/commit/ca9f32780bf5903bfeaaa509ca80251743d278ef))
* Update module github.com/gin-contrib/sse to v1.1.2 ([#483](https://github.com/d0ugal/mosquitto-exporter/issues/483)) ([be0c4f6](https://github.com/d0ugal/mosquitto-exporter/commit/be0c4f65b5480f7eab6882059a1756d85264bd88))
* Update module github.com/go-playground/validator/v10 to v10.30.4 ([#478](https://github.com/d0ugal/mosquitto-exporter/issues/478)) ([666c73f](https://github.com/d0ugal/mosquitto-exporter/commit/666c73f67c2da5bfb669a044100868aaad2bf612))
* Update module github.com/klauspost/compress to v1.20.0 ([#476](https://github.com/d0ugal/mosquitto-exporter/issues/476)) ([7573104](https://github.com/d0ugal/mosquitto-exporter/commit/7573104f2ae4ef8142cdcfc1126a8b51af6b20d6))
* Update module github.com/prometheus/client_model to v0.6.3 ([#468](https://github.com/d0ugal/mosquitto-exporter/issues/468)) ([2167811](https://github.com/d0ugal/mosquitto-exporter/commit/2167811fd0e4fa0616e4bd94795ccd0c91245937))
* Update module github.com/prometheus/common to v0.71.0 ([#469](https://github.com/d0ugal/mosquitto-exporter/issues/469)) ([6fb0e75](https://github.com/d0ugal/mosquitto-exporter/commit/6fb0e75c2b220b6899200efaf583350b2588f6d8))
* Update module github.com/prometheus/procfs to v0.22.0 ([#466](https://github.com/d0ugal/mosquitto-exporter/issues/466)) ([b3b7ea6](https://github.com/d0ugal/mosquitto-exporter/commit/b3b7ea60093cf41ce8a0d6aed65e1015062101e1))
* Update module github.com/quic-go/quic-go to v0.62.0 ([#467](https://github.com/d0ugal/mosquitto-exporter/issues/467)) ([ccbad18](https://github.com/d0ugal/mosquitto-exporter/commit/ccbad18947c0cdf893b9cae5290bfca22f1b9219))
* Update module go.mongodb.org/mongo-driver/v2 to v2.8.1 ([#457](https://github.com/d0ugal/mosquitto-exporter/issues/457)) ([437bdfd](https://github.com/d0ugal/mosquitto-exporter/commit/437bdfd399f5ef2077bdbb78a63652633700af7a))
* Update module go.mongodb.org/mongo-driver/v2 to v2.8.2 ([#464](https://github.com/d0ugal/mosquitto-exporter/issues/464)) ([8331215](https://github.com/d0ugal/mosquitto-exporter/commit/8331215ce5e7fc1276309fd9a95239723824ae96))
* Update module go.mongodb.org/mongo-driver/v2 to v2.9.0 ([#482](https://github.com/d0ugal/mosquitto-exporter/issues/482)) ([cae8cf0](https://github.com/d0ugal/mosquitto-exporter/commit/cae8cf0cbc4712164aba6a0e1dd73548c05bd449))
* Update module golang.org/x/crypto to v0.56.0 ([#477](https://github.com/d0ugal/mosquitto-exporter/issues/477)) ([13ca142](https://github.com/d0ugal/mosquitto-exporter/commit/13ca142a59a0268d8bc1d300cd826819e4ade9b9))
* Update module golang.org/x/net to v0.58.0 ([#439](https://github.com/d0ugal/mosquitto-exporter/issues/439)) ([3375f8e](https://github.com/d0ugal/mosquitto-exporter/commit/3375f8e395f3d5a64bfb64ae4c476dc05a05f1f3))
* Update module google.golang.org/grpc to v1.83.1 ([#450](https://github.com/d0ugal/mosquitto-exporter/issues/450)) ([9a13533](https://github.com/d0ugal/mosquitto-exporter/commit/9a1353397da2d930272eb81bbf708a844367065c))
* Update module google.golang.org/grpc to v1.83.2 ([#458](https://github.com/d0ugal/mosquitto-exporter/issues/458)) ([a8f1a3b](https://github.com/d0ugal/mosquitto-exporter/commit/a8f1a3b3bf60bc83c6b4ad17fe63bf092c896622))
* Update opentelemetry-go monorepo to v1.46.0 ([#461](https://github.com/d0ugal/mosquitto-exporter/issues/461)) ([fb8c2b0](https://github.com/d0ugal/mosquitto-exporter/commit/fb8c2b03461e34bf4d921f939c79bf68cfc5e49c))
* Update opentelemetry-go-contrib monorepo to v0.71.0 ([#463](https://github.com/d0ugal/mosquitto-exporter/issues/463)) ([1c533b2](https://github.com/d0ugal/mosquitto-exporter/commit/1c533b25d5fe6856762d2f44c2e6b614b24500eb))

## [0.2.48](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.47...v0.2.48) (2026-08-12)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 6ac0973 ([#423](https://github.com/d0ugal/mosquitto-exporter/issues/423)) ([70ca575](https://github.com/d0ugal/mosquitto-exporter/commit/70ca57556e97de01b6f20c345fc85ab643a1763e))
* Update google.golang.org/genproto/googleapis/api digest to c8921c7 ([#430](https://github.com/d0ugal/mosquitto-exporter/issues/430)) ([3c65470](https://github.com/d0ugal/mosquitto-exporter/commit/3c65470b15c9969c5bad179ce27a4b8ff9f7a9ca))
* Update google.golang.org/genproto/googleapis/api digest to ec0a776 ([#433](https://github.com/d0ugal/mosquitto-exporter/issues/433)) ([375edac](https://github.com/d0ugal/mosquitto-exporter/commit/375edac10f8a6a5a03e083b8c0a5c36ea35cbc82))
* Update google.golang.org/genproto/googleapis/rpc digest to 6ac0973 ([#424](https://github.com/d0ugal/mosquitto-exporter/issues/424)) ([d9497bb](https://github.com/d0ugal/mosquitto-exporter/commit/d9497bb41dd1fd39201ec95e244379abe9ac773b))
* Update google.golang.org/genproto/googleapis/rpc digest to c8921c7 ([#431](https://github.com/d0ugal/mosquitto-exporter/issues/431)) ([3e458c0](https://github.com/d0ugal/mosquitto-exporter/commit/3e458c0b05e0073a374e4f38dbcbb97dd4f7e876))
* Update google.golang.org/genproto/googleapis/rpc digest to ec0a776 ([#434](https://github.com/d0ugal/mosquitto-exporter/issues/434)) ([6146872](https://github.com/d0ugal/mosquitto-exporter/commit/6146872d17a6d9fd910488cd97334aaf63d07cf0))
* Update module github.com/d0ugal/promexporter to v1.14.68 ([#421](https://github.com/d0ugal/mosquitto-exporter/issues/421)) ([752fadc](https://github.com/d0ugal/mosquitto-exporter/commit/752fadceb23ac9a7f096a3137a97c43f06b62a12))
* Update module github.com/grafana/pyroscope-go to v1.4.2 ([#436](https://github.com/d0ugal/mosquitto-exporter/issues/436)) ([389dc1c](https://github.com/d0ugal/mosquitto-exporter/commit/389dc1c97ece9e70360b562949450e5a9196c3fd))
* Update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.30.0 ([#428](https://github.com/d0ugal/mosquitto-exporter/issues/428)) ([3db7abc](https://github.com/d0ugal/mosquitto-exporter/commit/3db7abc187de95d7b37d805298df914888584bd9))
* Update module github.com/klauspost/compress to v1.19.2 ([#429](https://github.com/d0ugal/mosquitto-exporter/issues/429)) ([60a0095](https://github.com/d0ugal/mosquitto-exporter/commit/60a0095dba59191b2b8fff417aae51f3e51c75f0))
* Update module github.com/ugorji/go/codec to v1.3.2 ([#426](https://github.com/d0ugal/mosquitto-exporter/issues/426)) ([f239214](https://github.com/d0ugal/mosquitto-exporter/commit/f239214bcb9e7559f0dddcd08b57a0be7a8838ca))
* Update module golang.org/x/arch to v0.30.0 ([#432](https://github.com/d0ugal/mosquitto-exporter/issues/432)) ([600f837](https://github.com/d0ugal/mosquitto-exporter/commit/600f83743e4c870e124ec3b86a4e34bdf600a012))
* Update module golang.org/x/crypto to v0.55.0 ([#437](https://github.com/d0ugal/mosquitto-exporter/issues/437)) ([c9779db](https://github.com/d0ugal/mosquitto-exporter/commit/c9779db8f0e1817a135ed408f3681d4300c3f88b))
* Update module google.golang.org/protobuf to v1.36.12 ([#435](https://github.com/d0ugal/mosquitto-exporter/issues/435)) ([0feaa61](https://github.com/d0ugal/mosquitto-exporter/commit/0feaa619d7478ddc4ba60522d5b173db3dc25e53))
* Update opentelemetry-go monorepo to v1.45.0 ([#425](https://github.com/d0ugal/mosquitto-exporter/issues/425)) ([1b55e0f](https://github.com/d0ugal/mosquitto-exporter/commit/1b55e0f46ecbe14459943246ecbec685312a49cc))
* Update opentelemetry-go-contrib monorepo to v0.70.0 ([#427](https://github.com/d0ugal/mosquitto-exporter/issues/427)) ([6fd2967](https://github.com/d0ugal/mosquitto-exporter/commit/6fd2967b6eaf6227deb01707d54125e797cf7ca6))

## [0.2.47](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.46...v0.2.47) (2026-07-30)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 0afa2a6 ([f3d7414](https://github.com/d0ugal/mosquitto-exporter/commit/f3d74148193094fc024ff631db7a341f99a2c1cf))
* Update google.golang.org/genproto/googleapis/api digest to 3fe39f3 ([#404](https://github.com/d0ugal/mosquitto-exporter/issues/404)) ([2ae6201](https://github.com/d0ugal/mosquitto-exporter/commit/2ae6201465d62fcd42ae5d4eb1ef04e1300824f0))
* Update google.golang.org/genproto/googleapis/api digest to 6c54ddd ([#413](https://github.com/d0ugal/mosquitto-exporter/issues/413)) ([2f2662f](https://github.com/d0ugal/mosquitto-exporter/commit/2f2662f9db4fdc47f2419a0605fb91bee4fe68fb))
* Update google.golang.org/genproto/googleapis/api digest to 7274b71 ([#403](https://github.com/d0ugal/mosquitto-exporter/issues/403)) ([73b0101](https://github.com/d0ugal/mosquitto-exporter/commit/73b0101846c094e25ca70f31e8645ace4b264e2e))
* Update google.golang.org/genproto/googleapis/api digest to 8efbd57 ([#417](https://github.com/d0ugal/mosquitto-exporter/issues/417)) ([a863218](https://github.com/d0ugal/mosquitto-exporter/commit/a863218a216f2bef297cb4f1388f9b1631835589))
* Update google.golang.org/genproto/googleapis/api digest to b2f2020 ([#410](https://github.com/d0ugal/mosquitto-exporter/issues/410)) ([735f3bf](https://github.com/d0ugal/mosquitto-exporter/commit/735f3bf23b164002991a97c3b460bc723e6ea700))
* Update google.golang.org/genproto/googleapis/rpc digest to 0afa2a6 ([4fef20d](https://github.com/d0ugal/mosquitto-exporter/commit/4fef20d26cb0dc17a7ff4d911d1937860f3308da))
* Update google.golang.org/genproto/googleapis/rpc digest to 3fe39f3 ([#405](https://github.com/d0ugal/mosquitto-exporter/issues/405)) ([c7f0b14](https://github.com/d0ugal/mosquitto-exporter/commit/c7f0b1447ea488f4c31fce4da7b12ac0d5536b95))
* Update google.golang.org/genproto/googleapis/rpc digest to 6c54ddd ([#414](https://github.com/d0ugal/mosquitto-exporter/issues/414)) ([a436d03](https://github.com/d0ugal/mosquitto-exporter/commit/a436d0317f5ef82eb82de2e35d8abd88a7a2e6d4))
* Update google.golang.org/genproto/googleapis/rpc digest to 8efbd57 ([#418](https://github.com/d0ugal/mosquitto-exporter/issues/418)) ([67444f8](https://github.com/d0ugal/mosquitto-exporter/commit/67444f83d6801fc1ec8cf46cc1f5e592361606c5))
* Update google.golang.org/genproto/googleapis/rpc digest to b2f2020 ([#411](https://github.com/d0ugal/mosquitto-exporter/issues/411)) ([069be04](https://github.com/d0ugal/mosquitto-exporter/commit/069be04bd5e7ad2bfd77832dca42b70d6da65c75))
* Update module github.com/bytedance/sonic/loader to v0.5.2 ([#419](https://github.com/d0ugal/mosquitto-exporter/issues/419)) ([6136deb](https://github.com/d0ugal/mosquitto-exporter/commit/6136deb4a306dccb6c80766a13be26940f360a70))
* Update module github.com/gabriel-vasile/mimetype to v1.4.14 ([eccc809](https://github.com/d0ugal/mosquitto-exporter/commit/eccc80951658a4a88b18aac1406c196f8743ac00))
* Update module github.com/gabriel-vasile/mimetype to v1.4.15 ([#406](https://github.com/d0ugal/mosquitto-exporter/issues/406)) ([145e365](https://github.com/d0ugal/mosquitto-exporter/commit/145e36509dcaa1234c00d4f0e7373b7f3a41b36c))
* Update module github.com/go-logr/logr to v1.4.4 ([23c0bed](https://github.com/d0ugal/mosquitto-exporter/commit/23c0bed9ef5f8267fde340b7bad54ec6c32bb15c))
* Update module github.com/klauspost/compress to v1.19.1 ([4a97dd9](https://github.com/d0ugal/mosquitto-exporter/commit/4a97dd938206c2321974c1331db78d92f2bb606f))
* Update module github.com/leodido/go-urn to v1.5.0 ([#401](https://github.com/d0ugal/mosquitto-exporter/issues/401)) ([3c4c6b3](https://github.com/d0ugal/mosquitto-exporter/commit/3c4c6b37e840f9823254b271e46d2c73f8cdd0cb))
* Update module github.com/mattn/go-isatty to v0.0.23 ([4fe1e5e](https://github.com/d0ugal/mosquitto-exporter/commit/4fe1e5eda292858d55a71635c551d270a2376500))
* Update module github.com/mattn/go-isatty to v0.0.24 ([#407](https://github.com/d0ugal/mosquitto-exporter/issues/407)) ([8ef7927](https://github.com/d0ugal/mosquitto-exporter/commit/8ef7927842d0da03bede9d5b56e9a14ad3f26c29))
* Update module github.com/prometheus/client_golang to v1.24.0 ([20f3c59](https://github.com/d0ugal/mosquitto-exporter/commit/20f3c595de7fe4243e50760b158155effa91c0ec))
* Update module github.com/prometheus/client_golang to v1.24.1 ([#408](https://github.com/d0ugal/mosquitto-exporter/issues/408)) ([538ed4d](https://github.com/d0ugal/mosquitto-exporter/commit/538ed4dbbd6f34fe5bb40117922d02aeebf314a2))
* Update module github.com/prometheus/common to v0.70.1 ([a57c2b4](https://github.com/d0ugal/mosquitto-exporter/commit/a57c2b4a0a8a19aafe46b61fe6193cf91a7d5d6a))
* Update module github.com/quic-go/quic-go to v0.61.0 ([#412](https://github.com/d0ugal/mosquitto-exporter/issues/412)) ([c2591ed](https://github.com/d0ugal/mosquitto-exporter/commit/c2591ed85fe4d96348cc17ef2465fa451dfec1c7))
* Update module go.opentelemetry.io/proto/otlp to v1.11.0 ([6a412e8](https://github.com/d0ugal/mosquitto-exporter/commit/6a412e85150e8125aa87c3d3569f3cdab082efaa))
* Update module google.golang.org/grpc to v1.83.0 ([#420](https://github.com/d0ugal/mosquitto-exporter/issues/420)) ([e799f1e](https://github.com/d0ugal/mosquitto-exporter/commit/e799f1ecdf0c7068ad0b1c29ae2ae263c5e24d82))

## [0.2.46](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.45...v0.2.46) (2026-07-16)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to bcc9394 ([88dc3cf](https://github.com/d0ugal/mosquitto-exporter/commit/88dc3cfdeb71f9f85266bbe3c83f804f981ff483))
* Update google.golang.org/genproto/googleapis/api digest to e75dac1 ([bb76729](https://github.com/d0ugal/mosquitto-exporter/commit/bb767290f0133f918c4ff0fec43962a232f6e06c))
* Update google.golang.org/genproto/googleapis/api digest to f5fc221 ([e94ee43](https://github.com/d0ugal/mosquitto-exporter/commit/e94ee4316f680f729fe4f1adf69427fc4b712a95))
* Update google.golang.org/genproto/googleapis/rpc digest to e75dac1 ([db0f9a6](https://github.com/d0ugal/mosquitto-exporter/commit/db0f9a6374f5fefe2250f18a40221a6a9e4136d3))
* Update module google.golang.org/grpc to v1.82.1 ([7e6eaaf](https://github.com/d0ugal/mosquitto-exporter/commit/7e6eaaf4c0e2a5b5ed1513f81e481460f41c8674))

## [0.2.45](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.44...v0.2.45) (2026-07-14)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 142c488 ([ef49193](https://github.com/d0ugal/mosquitto-exporter/commit/ef49193a08144226f58eebb6cf30d6d18896b9ad))
* Update google.golang.org/genproto/googleapis/rpc digest to f5fc221 ([5f9e965](https://github.com/d0ugal/mosquitto-exporter/commit/5f9e9658acc69c91a7baacbb419d4c7c4f6f0e74))
* Update module github.com/d0ugal/promexporter to v1.14.67 ([04e6ed4](https://github.com/d0ugal/mosquitto-exporter/commit/04e6ed49d32a7b0732458660da9935727899317f))

## [0.2.44](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.43...v0.2.44) (2026-07-10)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.66 ([1f449ee](https://github.com/d0ugal/mosquitto-exporter/commit/1f449eef5558c129262936f43db758490b784cf5))
* Update module github.com/grafana/pyroscope-go to v1.4.1 ([624a02f](https://github.com/d0ugal/mosquitto-exporter/commit/624a02f6732835e3283f7631fc758498e986d5ec))
* Update module github.com/grafana/pyroscope-go/godeltaprof to v0.1.12 ([e4d289d](https://github.com/d0ugal/mosquitto-exporter/commit/e4d289dbab06ad2616ed11670078f83af6980852))
* Update module github.com/prometheus/common to v0.70.0 ([5d28bfe](https://github.com/d0ugal/mosquitto-exporter/commit/5d28bfe4c9724dc4aad8f18a4d747dc7e40bb7cf))
* Update module go.mongodb.org/mongo-driver/v2 to v2.8.0 ([c53ccf9](https://github.com/d0ugal/mosquitto-exporter/commit/c53ccf9b936e3a6ded0981610929c3a0aa05d8ca))
* Update module golang.org/x/arch to v0.29.0 ([9d2daf5](https://github.com/d0ugal/mosquitto-exporter/commit/9d2daf515757417d8824af185ace6fb87e82e0d0))
* Update module golang.org/x/crypto to v0.54.0 ([d6e1e1b](https://github.com/d0ugal/mosquitto-exporter/commit/d6e1e1bb1a7ba34e67b543fda5b61effcfa9548c))
* Update module golang.org/x/net to v0.57.0 ([9f61cd7](https://github.com/d0ugal/mosquitto-exporter/commit/9f61cd7ca800dc322f9b57d4050a0e4fce6527d2))

## [0.2.43](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.42...v0.2.43) (2026-07-08)


### Bug Fixes

* Update go toolchain directive to v1.26.5 ([9e78ec1](https://github.com/d0ugal/mosquitto-exporter/commit/9e78ec18842374008e0f4d4c895f24affcbd23be))
* Update module github.com/d0ugal/promexporter to v1.14.65 ([f906b32](https://github.com/d0ugal/mosquitto-exporter/commit/f906b32a07a60c8a1123dc67255d1d61850c8021))

## [0.2.42](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.41...v0.2.42) (2026-07-07)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to f0a9213 ([1d95c81](https://github.com/d0ugal/mosquitto-exporter/commit/1d95c8144b3562c86f5f781a85ef4b704c380952))
* Update google.golang.org/genproto/googleapis/rpc digest to f0a9213 ([959bf41](https://github.com/d0ugal/mosquitto-exporter/commit/959bf417cf376083de2784ed78ca3f5e63e171d3))
* Update module golang.org/x/text to v0.39.0 ([cf8fea9](https://github.com/d0ugal/mosquitto-exporter/commit/cf8fea91f40a352c1796d413930dbb2b1be9e67b))

## [0.2.41](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.40...v0.2.41) (2026-07-05)


### Bug Fixes

* Update module github.com/grafana/pyroscope-go to v1.4.0 ([91b240a](https://github.com/d0ugal/mosquitto-exporter/commit/91b240abe1fa77ae5fa27bc62f92f69418e197a9))
* Update module github.com/pelletier/go-toml/v2 to v2.4.3 ([08bd295](https://github.com/d0ugal/mosquitto-exporter/commit/08bd2950b7fe5903d66426ab95b865bf2743e16d))

## [0.2.40](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.39...v0.2.40) (2026-07-01)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 925bb5d ([24a90a5](https://github.com/d0ugal/mosquitto-exporter/commit/24a90a58edb656f30814c2e06bd28d747e6f4cdf))
* Update google.golang.org/genproto/googleapis/rpc digest to 925bb5d ([1da38d3](https://github.com/d0ugal/mosquitto-exporter/commit/1da38d3ec90808aa392c75d726310d8c5c4376d4))
* Update module github.com/cenkalti/backoff/v5 to v7 ([d27eae8](https://github.com/d0ugal/mosquitto-exporter/commit/d27eae8343a66bde0475f2522cac884388ff5e74))
* Update module github.com/klauspost/compress to v1.18.7 ([a305632](https://github.com/d0ugal/mosquitto-exporter/commit/a30563273eb701a18d6282fc652a41f9b09d96d1))
* Update module github.com/klauspost/compress to v1.19.0 ([9d18c27](https://github.com/d0ugal/mosquitto-exporter/commit/9d18c276e674bec398917b641c6cff6b8a3d8230))
* Update module github.com/klauspost/cpuid/v2 to v2.4.0 ([f787d75](https://github.com/d0ugal/mosquitto-exporter/commit/f787d75c63dd4eb7666a636807b9aacade32c85b))
* Update module github.com/prometheus/procfs to v0.21.1 ([9bce3a6](https://github.com/d0ugal/mosquitto-exporter/commit/9bce3a61640391b21d689aedc6469cd904e63085))
* Update module google.golang.org/grpc to v1.82.0 ([0bf4830](https://github.com/d0ugal/mosquitto-exporter/commit/0bf4830f30153b5d547606d4bc975f2ae2f3697a))

## [0.2.39](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.38...v0.2.39) (2026-06-27)


### Bug Fixes

* Update module github.com/prometheus/procfs to v0.21.0 ([9931178](https://github.com/d0ugal/mosquitto-exporter/commit/9931178b0aed8a3b8484b13f31faab5cb8c99d35))

## [0.2.38](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.37...v0.2.38) (2026-06-24)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to b703f56 ([fcd439f](https://github.com/d0ugal/mosquitto-exporter/commit/fcd439fa12be1db1e717135063b9cfbee144440f))
* Update google.golang.org/genproto/googleapis/rpc digest to b703f56 ([95e1e7a](https://github.com/d0ugal/mosquitto-exporter/commit/95e1e7a5ce77744fb629adbd04f5ac5e223144c3))
* Update module github.com/pelletier/go-toml/v2 to v2.4.1 ([cadfa5a](https://github.com/d0ugal/mosquitto-exporter/commit/cadfa5a4d51ad3a44b16a7f2e20cc0efe1ca5d39))
* Update module github.com/pelletier/go-toml/v2 to v2.4.2 ([cb724f5](https://github.com/d0ugal/mosquitto-exporter/commit/cb724f593368f53ae130fab9ecf30ce6c02ee245))

## [0.2.37](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.36...v0.2.37) (2026-06-19)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 87f3d3e ([6fdd001](https://github.com/d0ugal/mosquitto-exporter/commit/6fdd0012360ff604dd135cc5bc0e4a0d89ac8d9a))
* Update google.golang.org/genproto/googleapis/rpc digest to 87f3d3e ([6887586](https://github.com/d0ugal/mosquitto-exporter/commit/688758684570bddacba44f399f8694719b3a4217))

## [0.2.36](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.35...v0.2.36) (2026-06-18)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/rpc digest to 62b3387 ([a8826eb](https://github.com/d0ugal/mosquitto-exporter/commit/a8826ebde07f5d800a69bdfbe0c3012976698049))
* Update module github.com/cenkalti/backoff/v5 to v6 ([af8072c](https://github.com/d0ugal/mosquitto-exporter/commit/af8072c37e54566294b073e937afa5146ef2d459))
* Update module github.com/pelletier/go-toml/v2 to v2.4.0 ([b28ae64](https://github.com/d0ugal/mosquitto-exporter/commit/b28ae64f47325b8d22f38210d08166138b7e6993))
* Update module github.com/prometheus/common to v0.69.0 ([9aa9d0d](https://github.com/d0ugal/mosquitto-exporter/commit/9aa9d0da7b3be5154737fe4bf4304bb28acc289e))
* Update module go.mongodb.org/mongo-driver/v2 to v2.6.1 ([a7dc190](https://github.com/d0ugal/mosquitto-exporter/commit/a7dc190cfb4b060785d2a3ccd027e7abb91d0ad4))
* Update module go.mongodb.org/mongo-driver/v2 to v2.7.0 ([00856de](https://github.com/d0ugal/mosquitto-exporter/commit/00856de7068cb3659096e29a954f1451e2ebc477))

## [0.2.35](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.34...v0.2.35) (2026-06-16)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 62b3387 ([3af6058](https://github.com/d0ugal/mosquitto-exporter/commit/3af60583995a97bd568478dd3e17a38118d026ca))

## [0.2.34](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.33...v0.2.34) (2026-06-11)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 4308a22 ([38faab1](https://github.com/d0ugal/mosquitto-exporter/commit/38faab11233c9a21f99836c9eba2ff3332f8def1))
* Update google.golang.org/genproto/googleapis/api digest to 7ab31c2 ([d31521f](https://github.com/d0ugal/mosquitto-exporter/commit/d31521ffe1146ea0aa2e645c5a34c389ffe07fb2))
* Update google.golang.org/genproto/googleapis/rpc digest to 4308a22 ([73496fa](https://github.com/d0ugal/mosquitto-exporter/commit/73496faed6a684c9ce0599052cb5f96c0908987b))
* Update google.golang.org/genproto/googleapis/rpc digest to 7ab31c2 ([7b36a7a](https://github.com/d0ugal/mosquitto-exporter/commit/7b36a7a44ea5da9be4e7f3abdd5df10be2f60ac7))
* Update module golang.org/x/arch to v0.28.0 ([551971d](https://github.com/d0ugal/mosquitto-exporter/commit/551971df98734ea2304dac4b0e0c0257b43458d0))
* Update module golang.org/x/crypto to v0.53.0 ([516ccd0](https://github.com/d0ugal/mosquitto-exporter/commit/516ccd0b908327ad00eebcd18944bc50d14b0602))
* Update module golang.org/x/net to v0.56.0 ([c57f136](https://github.com/d0ugal/mosquitto-exporter/commit/c57f1361c2e3f6fc1563b3f791904ae67eac8549))
* Update module golang.org/x/sync to v0.21.0 ([90f3b99](https://github.com/d0ugal/mosquitto-exporter/commit/90f3b9951910c8b9a9c36fead9596ed6e4e4df23))

## [0.2.33](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.32...v0.2.33) (2026-06-07)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.64 ([ad4d0ab](https://github.com/d0ugal/mosquitto-exporter/commit/ad4d0ab3001136ea19d2fe636d84a21d56ad135d))
* Update module github.com/quic-go/quic-go to v0.60.0 ([538f5ed](https://github.com/d0ugal/mosquitto-exporter/commit/538f5ed557c46f3bcfe0e6e8d45a83e6ca613121))

## [0.2.32](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.31...v0.2.32) (2026-06-04)


### Bug Fixes

* Update module github.com/bytedance/sonic to v1.15.2 ([3ee5ffc](https://github.com/d0ugal/mosquitto-exporter/commit/3ee5ffce1b4f990b44a3602195c0f9cd8fb9fe39))

## [0.2.31](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.30...v0.2.31) (2026-06-03)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.63 ([e91e16f](https://github.com/d0ugal/mosquitto-exporter/commit/e91e16f177deee38cbf9337ce5ef7b46c98fa767))

## [0.2.30](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.29...v0.2.30) (2026-06-03)


### Bug Fixes

* Update go toolchain directive to v1.26.4 ([2d7db0b](https://github.com/d0ugal/mosquitto-exporter/commit/2d7db0b89df6d9375deac25e332df9ce1f675a85))
* Update module github.com/d0ugal/promexporter to v1.14.62 ([c59269c](https://github.com/d0ugal/mosquitto-exporter/commit/c59269c1da8a6760c0895e01f02288c3c6dde1f4))
* Update module github.com/go-playground/validator/v10 to v10.30.3 ([064546a](https://github.com/d0ugal/mosquitto-exporter/commit/064546a2fa0940e5e7fb30329b4a3255bf4c8df1))
* Update module github.com/prometheus/common to v0.68.1 ([3072022](https://github.com/d0ugal/mosquitto-exporter/commit/3072022062c3723603a274d350d18acfe13f8f11))

## [0.2.29](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.28...v0.2.29) (2026-05-29)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.61 ([458cb53](https://github.com/d0ugal/mosquitto-exporter/commit/458cb53d87a5846764cf7ca1d22ebec991e9ec0f))

## [0.2.28](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.27...v0.2.28) (2026-05-28)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.60 ([cb0eba4](https://github.com/d0ugal/mosquitto-exporter/commit/cb0eba476b3e350a3f24c0e4ca0a4b95e5de8cf9))
* Update module github.com/grafana/pyroscope-go to v1.3.1 ([8c54ef4](https://github.com/d0ugal/mosquitto-exporter/commit/8c54ef49137dca0f065160fcc5fd674f995aaeaa))
* Update module github.com/grafana/pyroscope-go/godeltaprof to v0.1.11 ([04c38e6](https://github.com/d0ugal/mosquitto-exporter/commit/04c38e6e4b22e6c43cabc63008c29ca6a48fb866))
* Update opentelemetry-go monorepo to v1.44.0 ([aa00583](https://github.com/d0ugal/mosquitto-exporter/commit/aa0058306dd2171a2a77c5ff079040f7a4069ace))
* Update opentelemetry-go-contrib monorepo to v0.69.0 ([d5ff8cc](https://github.com/d0ugal/mosquitto-exporter/commit/d5ff8cc0eb352a47261a94056378867141e2937c))

## [0.2.27](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.26...v0.2.27) (2026-05-26)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 0a33c5d ([98918ea](https://github.com/d0ugal/mosquitto-exporter/commit/98918ea7dd4ce289b3de775e9522e2b6dcca6a16))
* Update google.golang.org/genproto/googleapis/api digest to 3dc84a4 ([e8b8db2](https://github.com/d0ugal/mosquitto-exporter/commit/e8b8db2b2fba044c98c982b892fc232ed5849f1f))
* Update google.golang.org/genproto/googleapis/rpc digest to 0a33c5d ([86cf922](https://github.com/d0ugal/mosquitto-exporter/commit/86cf92282a8d489b27c00ffc2c173afc2e8fdb56))
* Update google.golang.org/genproto/googleapis/rpc digest to 9641223 ([fa510ed](https://github.com/d0ugal/mosquitto-exporter/commit/fa510ed09b8751dc6c34076cde82fea7788590b1))
* Update module github.com/d0ugal/promexporter to v1.14.59 ([ea13899](https://github.com/d0ugal/mosquitto-exporter/commit/ea13899dd393044988969da09eb6722a98af225f))

## [0.2.26](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.25...v0.2.26) (2026-05-22)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 9641223 ([2f6840e](https://github.com/d0ugal/mosquitto-exporter/commit/2f6840e7f124543b59f63237cefcdc7e05cdbb31))
* Update module github.com/d0ugal/promexporter to v1.14.58 ([c27935d](https://github.com/d0ugal/mosquitto-exporter/commit/c27935dbf5632381fa067ac1704ae6ab5008d60e))

## [0.2.25](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.24...v0.2.25) (2026-05-22)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.57 ([e475bf3](https://github.com/d0ugal/mosquitto-exporter/commit/e475bf3b87209052c7b274ae2f404480e73d8a5b))
* Update module golang.org/x/crypto to v0.52.0 ([b8946d4](https://github.com/d0ugal/mosquitto-exporter/commit/b8946d4da0bcbffb200980208500c69a07034a20))
* Update module golang.org/x/net to v0.55.0 ([9a81adf](https://github.com/d0ugal/mosquitto-exporter/commit/9a81adf67e61cb25a7743f6d50ee9c7e32e4e385))
* Update module golang.org/x/sys to v0.45.0 ([ba92b7e](https://github.com/d0ugal/mosquitto-exporter/commit/ba92b7e6692f38d16ed9e6e28d10f59fd82e6acf))

## [0.2.24](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.23...v0.2.24) (2026-05-19)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 037a81a ([b56aba3](https://github.com/d0ugal/mosquitto-exporter/commit/b56aba371e5f753cef4a7f71bd73fad31caf0fc5))
* Update google.golang.org/genproto/googleapis/api digest to aa98bba ([5283cf6](https://github.com/d0ugal/mosquitto-exporter/commit/5283cf63556bc15021bd81958cc538e192510027))
* Update google.golang.org/genproto/googleapis/rpc digest to 037a81a ([33b4d57](https://github.com/d0ugal/mosquitto-exporter/commit/33b4d5764cf432f0a95bfee026315311e612e5d1))
* Update google.golang.org/genproto/googleapis/rpc digest to aa98bba ([c522f94](https://github.com/d0ugal/mosquitto-exporter/commit/c522f94bade0f8ee58ea56e6694d5f26a2e9ccad))
* Update module github.com/d0ugal/promexporter to v1.14.56 ([ec07391](https://github.com/d0ugal/mosquitto-exporter/commit/ec07391896480ad9dbdeb84f30eebeda9ee205e0))

## [0.2.23](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.22...v0.2.23) (2026-05-14)


### Bug Fixes

* Update module google.golang.org/grpc to v1.81.1 ([de5cad7](https://github.com/d0ugal/mosquitto-exporter/commit/de5cad74c9612df45b84aba80873d71b05549561))

## [0.2.22](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.21...v0.2.22) (2026-05-12)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.55 ([3537d7a](https://github.com/d0ugal/mosquitto-exporter/commit/3537d7a0a0a9e79c28cc63871669eed1ad32c87f))

## [0.2.21](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.20...v0.2.21) (2026-05-11)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 3700d41 ([afe2f47](https://github.com/d0ugal/mosquitto-exporter/commit/afe2f47c29aaf2afacc3e4dc2de335a225b35760))
* Update google.golang.org/genproto/googleapis/rpc digest to 3700d41 ([4d69f83](https://github.com/d0ugal/mosquitto-exporter/commit/4d69f8378c960549e8615b8ee2596146e07029f6))
* Update module github.com/d0ugal/promexporter to v1.14.54 ([52fb108](https://github.com/d0ugal/mosquitto-exporter/commit/52fb108d9c8985810f23b18583ed541c5b8bca58))

## [0.2.20](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.19...v0.2.20) (2026-05-11)


### Bug Fixes

* Update go toolchain directive to v1.26.3 ([fb4d706](https://github.com/d0ugal/mosquitto-exporter/commit/fb4d706f4d9d494ff6b9ed2b9ddeca29547182eb))
* Update module github.com/d0ugal/promexporter to v1.14.53 ([45b5987](https://github.com/d0ugal/mosquitto-exporter/commit/45b598741250475a41c9a10198fc76ee27a1c6a3))
* Update module github.com/quic-go/quic-go to v0.59.1 ([3f62d31](https://github.com/d0ugal/mosquitto-exporter/commit/3f62d31aa40425ab7aceab087192cb921857ae55))
* Update module golang.org/x/arch to v0.27.0 ([158bc7a](https://github.com/d0ugal/mosquitto-exporter/commit/158bc7a4111c4aa7ad18bc104a11d8d528bb67a8))
* Update module golang.org/x/crypto to v0.51.0 ([04d2bcc](https://github.com/d0ugal/mosquitto-exporter/commit/04d2bcc162f2969d01dff339c9503dc054d2e5c7))
* Update module golang.org/x/net to v0.54.0 ([179b119](https://github.com/d0ugal/mosquitto-exporter/commit/179b119a5118728514dc5e05ebdfdd0b30b29143))
* Update module golang.org/x/sys to v0.44.0 ([3b55afb](https://github.com/d0ugal/mosquitto-exporter/commit/3b55afbe92eceb299c0de1718fb5ce776eec9e32))
* Update module golang.org/x/text to v0.37.0 ([3c0af8a](https://github.com/d0ugal/mosquitto-exporter/commit/3c0af8a1cfb573409b8e3d9c6cb77a26bb58da33))

## [0.2.19](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.18...v0.2.19) (2026-05-07)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.51 ([4090129](https://github.com/d0ugal/mosquitto-exporter/commit/40901294af401fcd76caf6134efc17c59f8f1d93))

## [0.2.18](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.17...v0.2.18) (2026-05-06)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.50 ([f1f82c1](https://github.com/d0ugal/mosquitto-exporter/commit/f1f82c1ae9ebbd4217d77f93419e362e53c9383a))
* Update module github.com/grafana/pyroscope-go to v1.3.0 ([f41651f](https://github.com/d0ugal/mosquitto-exporter/commit/f41651fd0da08e9757630d7e7cd1a56fd2d13bb4))
* Update module github.com/grafana/pyroscope-go/godeltaprof to v0.1.10 ([cccda10](https://github.com/d0ugal/mosquitto-exporter/commit/cccda1050f752ecb05a0f3d0fb74313a823754a8))

## [0.2.17](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.16...v0.2.17) (2026-05-04)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 60b97b3 ([eb0e1e1](https://github.com/d0ugal/mosquitto-exporter/commit/eb0e1e165a328ac155217147d96481f5c5e5500b))

## [0.2.16](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.15...v0.2.16) (2026-05-04)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/rpc digest to 60b97b3 ([23acd0d](https://github.com/d0ugal/mosquitto-exporter/commit/23acd0d490a0ba42891bf95abbb7f6fbd8695201))

## [0.2.15](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.14...v0.2.15) (2026-05-04)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.49 ([b93c275](https://github.com/d0ugal/mosquitto-exporter/commit/b93c27533b48bfe6d6d666e9dd40e4886651b12b))
* Update module google.golang.org/grpc to v1.81.0 ([1e2e2d9](https://github.com/d0ugal/mosquitto-exporter/commit/1e2e2d950c555cec17fc3b53cb654ea53cf84830))

## [0.2.14](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.13...v0.2.14) (2026-05-02)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.48 ([12bf1cc](https://github.com/d0ugal/mosquitto-exporter/commit/12bf1cce51209015cff6931b9dc2be81111ab087))

## [0.2.13](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.12...v0.2.13) (2026-05-01)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.47 ([2442a01](https://github.com/d0ugal/mosquitto-exporter/commit/2442a01756a6609eb2f253152de045a8f7331a8f))
* Update module github.com/pelletier/go-toml/v2 to v2.3.1 ([a1b76d2](https://github.com/d0ugal/mosquitto-exporter/commit/a1b76d2eb7480953262c457b3f78ce3a8bf656ab))

## [0.2.12](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.11...v0.2.12) (2026-04-30)


### Bug Fixes

* Update module github.com/cloudwego/base64x to v0.1.7 ([16b670d](https://github.com/d0ugal/mosquitto-exporter/commit/16b670d848477fde6f711e63305fc2753ffef634))
* Update module github.com/d0ugal/promexporter to v1.14.46 ([1a4ba10](https://github.com/d0ugal/mosquitto-exporter/commit/1a4ba104918f3e44e5f84e3d3e89f3b479e47a1a))
* Update module github.com/klauspost/compress to v1.18.6 ([5d93787](https://github.com/d0ugal/mosquitto-exporter/commit/5d937875e166bab8d9c06e5c1d28de57e2d55321))
* Update module go.mongodb.org/mongo-driver/v2 to v2.6.0 ([c27725b](https://github.com/d0ugal/mosquitto-exporter/commit/c27725b343e0fb90289fb1f5ee087c2f1659b132))

## [0.2.11](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.10...v0.2.11) (2026-04-27)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 7cedc36 ([79c0360](https://github.com/d0ugal/mosquitto-exporter/commit/79c0360696f32a26eefcb67218b53f967620f95d))
* Update google.golang.org/genproto/googleapis/rpc digest to 7cedc36 ([1eb1900](https://github.com/d0ugal/mosquitto-exporter/commit/1eb1900fd742db2237796134c437d4384e19b605))
* Update module github.com/bytedance/sonic to v1.15.1 ([db39550](https://github.com/d0ugal/mosquitto-exporter/commit/db395507aace1addb544dde9148fac98d171bce2))
* Update module github.com/d0ugal/promexporter to v1.14.44 ([47da0bc](https://github.com/d0ugal/mosquitto-exporter/commit/47da0bcabef8a2b70fcdbd7ccb64c802e88a7c46))
* Update module github.com/d0ugal/promexporter to v1.14.45 ([23b2c9e](https://github.com/d0ugal/mosquitto-exporter/commit/23b2c9e8fe1d790d3782c042081c0a962f5b56bb))

## [0.2.10](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.9...v0.2.10) (2026-04-27)


### Bug Fixes

* Update module github.com/mattn/go-isatty to v0.0.22 ([24e10e4](https://github.com/d0ugal/mosquitto-exporter/commit/24e10e42fc7daeab8431e34cd021bf4ad1da5215))

## [0.2.9](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.8...v0.2.9) (2026-04-26)


### Bug Fixes

* use RELEASE_TOKEN in auto-format workflow to trigger CI ([9752edc](https://github.com/d0ugal/mosquitto-exporter/commit/9752edcc75af700714183a8176b50d218406a957))

## [0.2.8](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.7...v0.2.8) (2026-04-26)


### Bug Fixes

* add CONFIG_FROM_ENV to Docker Compose example ([3653277](https://github.com/d0ugal/mosquitto-exporter/commit/3653277ca38989e933aa897e046c0cbd5954710e))
* deprecate --config-from-env flag with a runtime warning ([1919e6b](https://github.com/d0ugal/mosquitto-exporter/commit/1919e6b4f2afaf7382557732823ea078cc9e61c0))
* make yaml optional and always overlay env vars on config ([d612fb2](https://github.com/d0ugal/mosquitto-exporter/commit/d612fb2b9f6d0aa1cdfbadbe39fac132c8bb6912))

## [0.2.7](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.6...v0.2.7) (2026-04-21)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.43 ([04098be](https://github.com/d0ugal/mosquitto-exporter/commit/04098be9e04b5ad84713ead2141d93359d937c30))

## [0.2.6](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.5...v0.2.6) (2026-04-21)


### Bug Fixes

* remove trailing blank line in commits.yml ([4e1a84d](https://github.com/d0ugal/mosquitto-exporter/commit/4e1a84d83362e2bb66d888d06f224348f3bb4547))

## [0.2.5](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.4...v0.2.5) (2026-04-21)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.42 ([2215793](https://github.com/d0ugal/mosquitto-exporter/commit/22157935157504ab10d5aec7b2266c92bd0e4637))

## [0.2.4](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.3...v0.2.4) (2026-04-21)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to e10c466 ([f4a0f12](https://github.com/d0ugal/mosquitto-exporter/commit/f4a0f12c60f5c61755cb1a58463a5ce1a05cd613))
* Update google.golang.org/genproto/googleapis/rpc digest to e10c466 ([cb626c8](https://github.com/d0ugal/mosquitto-exporter/commit/cb626c8ceefdacf260ec6ccbd6c8170914df8ab4))

## [0.2.3](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.2...v0.2.3) (2026-04-17)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 85fdc51 ([71f37ca](https://github.com/d0ugal/mosquitto-exporter/commit/71f37cac9c606dae19bebe80bfe3e1f428597d9b))
* Update google.golang.org/genproto/googleapis/api digest to afd174a ([dd11847](https://github.com/d0ugal/mosquitto-exporter/commit/dd118472276b580d3d26d820ea249a84ccb50b17))
* Update google.golang.org/genproto/googleapis/rpc digest to afd174a ([5e0ae26](https://github.com/d0ugal/mosquitto-exporter/commit/5e0ae26b0dd6a8e04284b3092039b7d479ab5d43))
* Update module github.com/d0ugal/promexporter to v1.14.41 ([8722092](https://github.com/d0ugal/mosquitto-exporter/commit/8722092266b94a8359fd237d86a377eb495f08d6))
* Update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.29.0 ([64f95f9](https://github.com/d0ugal/mosquitto-exporter/commit/64f95f9a04cd4d4242b8fdae7c504b28109cedc8))
* Update module go.mongodb.org/mongo-driver/v2 to v2.5.1 ([8e5e04c](https://github.com/d0ugal/mosquitto-exporter/commit/8e5e04c0fc89cc6a9408f44ccade0877871eb31f))

## [0.2.2](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.1...v0.2.2) (2026-04-11)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.40 ([dc7ef38](https://github.com/d0ugal/mosquitto-exporter/commit/dc7ef38e54721be2ddb93be06211fefff3368c33))

## [0.2.1](https://github.com/d0ugal/mosquitto-exporter/compare/v0.2.0...v0.2.1) (2026-04-10)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.39 ([88b9f18](https://github.com/d0ugal/mosquitto-exporter/commit/88b9f18296ef84ab5038c683bb7d8ab917e07a4f))
* Update module golang.org/x/arch to v0.26.0 ([fe07f9a](https://github.com/d0ugal/mosquitto-exporter/commit/fe07f9a3535829492362cdb30c37acbf6fdd107c))

## [0.2.0](https://github.com/d0ugal/mosquitto-exporter/compare/v0.1.19...v0.2.0) (2026-04-10)


### Features

* expose broker version as mosquitto_broker_info metric ([8b17bd7](https://github.com/d0ugal/mosquitto-exporter/commit/8b17bd761f9e0283dffb818ff8010a89a7f1e534))


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.38 ([0bd3926](https://github.com/d0ugal/mosquitto-exporter/commit/0bd392602a74afb5a9cdb43a9ac89afa528a4f54))
* Update module golang.org/x/net to v0.53.0 ([9654123](https://github.com/d0ugal/mosquitto-exporter/commit/9654123e79aac944ea1f25f9c45813e88cb24bfe))

## [0.1.19](https://github.com/d0ugal/mosquitto-exporter/compare/v0.1.18...v0.1.19) (2026-04-09)


### Bug Fixes

* Update module golang.org/x/crypto to v0.50.0 ([f755ecd](https://github.com/d0ugal/mosquitto-exporter/commit/f755ecdc669e430808954fdd40b71c037b14e563))

## [0.1.18](https://github.com/d0ugal/mosquitto-exporter/compare/v0.1.17...v0.1.18) (2026-04-09)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.37 ([4f09eeb](https://github.com/d0ugal/mosquitto-exporter/commit/4f09eebd552b5a7450dddd0a256ee9252a294379))
* Update module golang.org/x/text to v0.36.0 ([113f559](https://github.com/d0ugal/mosquitto-exporter/commit/113f55970864c135c782d2bb18aeff75b89ff5d8))

## [0.1.17](https://github.com/d0ugal/mosquitto-exporter/compare/v0.1.16...v0.1.17) (2026-04-08)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.36 ([54740e8](https://github.com/d0ugal/mosquitto-exporter/commit/54740e82db7fd28be243302d361c72294a670d5f))
* Update module github.com/mattn/go-isatty to v0.0.21 ([00d9ff6](https://github.com/d0ugal/mosquitto-exporter/commit/00d9ff6074752eb3be1bcfaae42f95b5d32a2bf5))
* Update module golang.org/x/sys to v0.43.0 ([7cf796b](https://github.com/d0ugal/mosquitto-exporter/commit/7cf796b49154f764b7d8f4e23ad0ef5be12686a4))

## [0.1.16](https://github.com/d0ugal/mosquitto-exporter/compare/v0.1.15...v0.1.16) (2026-04-08)


### Bug Fixes

* Update dependency go to v1.26.2 ([44515f0](https://github.com/d0ugal/mosquitto-exporter/commit/44515f0d79eb73515d42e19e2e185f56ae6e1870))

## [0.1.15](https://github.com/d0ugal/mosquitto-exporter/compare/v0.1.14...v0.1.15) (2026-04-07)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.35 ([61195b8](https://github.com/d0ugal/mosquitto-exporter/commit/61195b80a94ca4e80cffad1545cfefbd9ee08db7))

## [0.1.14](https://github.com/d0ugal/mosquitto-exporter/compare/v0.1.13...v0.1.14) (2026-04-07)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.34 ([83f5953](https://github.com/d0ugal/mosquitto-exporter/commit/83f595364ad2ad40ce071b161fe9b5677d2a67c0))
* Update module go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin to v0.68.0 ([53a70ac](https://github.com/d0ugal/mosquitto-exporter/commit/53a70ac72d56d641eba5f73acc18c2d20abd52a9))
* Update module go.opentelemetry.io/contrib/instrumentation/runtime to v0.68.0 ([9184168](https://github.com/d0ugal/mosquitto-exporter/commit/9184168d2d6a1b511a9186491a4564b6738d2e6d))

## [0.1.13](https://github.com/d0ugal/mosquitto-exporter/compare/v0.1.12...v0.1.13) (2026-04-07)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 6f92a3b ([a6b3b36](https://github.com/d0ugal/mosquitto-exporter/commit/a6b3b3606689863df3dcb81d606bafe34bcc39a7))
* Update google.golang.org/genproto/googleapis/api digest to 8fb7ec1 ([27655fb](https://github.com/d0ugal/mosquitto-exporter/commit/27655fb4c1e86f805df34a5938d38db86595d420))
* Update google.golang.org/genproto/googleapis/rpc digest to 6f92a3b ([b6c8c9f](https://github.com/d0ugal/mosquitto-exporter/commit/b6c8c9fa5bcfc2b78706dee6f586aa92652fcd74))
* Update google.golang.org/genproto/googleapis/rpc digest to 8fb7ec1 ([716ed4a](https://github.com/d0ugal/mosquitto-exporter/commit/716ed4a404e249b059659edf127ecaf740409c82))

## [0.1.12](https://github.com/d0ugal/mosquitto-exporter/compare/v0.1.11...v0.1.12) (2026-04-04)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.33 ([7c6d42e](https://github.com/d0ugal/mosquitto-exporter/commit/7c6d42e2705256738006d14ec4a1a412f5fa9d1c))

## [0.1.11](https://github.com/d0ugal/mosquitto-exporter/compare/v0.1.10...v0.1.11) (2026-04-03)


### Bug Fixes

* Update opentelemetry-go monorepo to v1.43.0 ([95fa7f2](https://github.com/d0ugal/mosquitto-exporter/commit/95fa7f201cb857e5b32ea4d56a7f8c377f94006b))

## [0.1.10](https://github.com/d0ugal/mosquitto-exporter/compare/v0.1.9...v0.1.10) (2026-04-01)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.32 ([3972b5b](https://github.com/d0ugal/mosquitto-exporter/commit/3972b5b4bf88802676a1074a50346c0d2c0eddc5))

## [0.1.9](https://github.com/d0ugal/mosquitto-exporter/compare/v0.1.8...v0.1.9) (2026-04-01)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 9d38bb4 ([0741caf](https://github.com/d0ugal/mosquitto-exporter/commit/0741caf79cd4d99d3565ce2a6991d0880ee14cf3))
* Update google.golang.org/genproto/googleapis/api digest to f93e5f3 ([3fcc5ec](https://github.com/d0ugal/mosquitto-exporter/commit/3fcc5ecb2ff6c0fa2d0b5cb748c5057585e24ec6))
* Update google.golang.org/genproto/googleapis/rpc digest to 9d38bb4 ([ca600bd](https://github.com/d0ugal/mosquitto-exporter/commit/ca600bd9cbcee18b1c2eb3201f16a7faa9003baf))
* Update module google.golang.org/grpc to v1.80.0 ([f475853](https://github.com/d0ugal/mosquitto-exporter/commit/f475853aa070c2f3bba081c9c3e10f42cfd0d17d))

## [0.1.8](https://github.com/d0ugal/mosquitto-exporter/compare/v0.1.7...v0.1.8) (2026-03-31)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.31 ([e637066](https://github.com/d0ugal/mosquitto-exporter/commit/e637066995e10770f2461027a95971bceacd54b4))

## [0.1.7](https://github.com/d0ugal/mosquitto-exporter/compare/v0.1.6...v0.1.7) (2026-03-31)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to d5a96ad ([50e8218](https://github.com/d0ugal/mosquitto-exporter/commit/50e8218a0e9b918b123e6eb91696856d2b1abd0b))
* Update google.golang.org/genproto/googleapis/rpc digest to b2ae96c ([543cad0](https://github.com/d0ugal/mosquitto-exporter/commit/543cad006ec848596179ba6c2906bee800a86e3d))
* Update google.golang.org/genproto/googleapis/rpc digest to d5a96ad ([f7e67df](https://github.com/d0ugal/mosquitto-exporter/commit/f7e67dfe9af2c715ccb096dbcc6a15d8fd6d57cd))
* Update module github.com/go-playground/validator/v10 to v10.30.2 ([2791dd1](https://github.com/d0ugal/mosquitto-exporter/commit/2791dd129995257f526dfbc2a9b00982168c1600))

## [0.1.6](https://github.com/d0ugal/mosquitto-exporter/compare/v0.1.5...v0.1.6) (2026-03-30)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.30 ([6fec58c](https://github.com/d0ugal/mosquitto-exporter/commit/6fec58c4fb782245b18e5a5393858038eb200f0c))

## [0.1.5](https://github.com/d0ugal/mosquitto-exporter/compare/v0.1.4...v0.1.5) (2026-03-28)


### Bug Fixes

* Update module github.com/bytedance/sonic/loader to v0.5.1 ([aa6b25b](https://github.com/d0ugal/mosquitto-exporter/commit/aa6b25bc0a61d968c56855caf87ec30e504df472))
* Update module github.com/d0ugal/promexporter to v1.14.29 ([a0d8b46](https://github.com/d0ugal/mosquitto-exporter/commit/a0d8b46bbd4b8c3855fd003ee8a56c4db29dbfa2))
* Update module github.com/gin-contrib/sse to v1.1.1 ([2b0fc27](https://github.com/d0ugal/mosquitto-exporter/commit/2b0fc27af61439539ab1dbc1b7325c99508c4cc6))

## [0.1.4](https://github.com/d0ugal/mosquitto-exporter/compare/v0.1.3...v0.1.4) (2026-03-26)


### Bug Fixes

* Update module github.com/grafana/pyroscope-go to v1.2.8 ([3fc9c41](https://github.com/d0ugal/mosquitto-exporter/commit/3fc9c413ef47e4f6b89540accd8ed9ed4ee41ad7))

## [0.1.3](https://github.com/d0ugal/mosquitto-exporter/compare/v0.1.2...v0.1.3) (2026-03-25)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.28 ([688b0e3](https://github.com/d0ugal/mosquitto-exporter/commit/688b0e3e134bffa66be85d6b47ebdf1e69e82fe7))

## [0.1.2](https://github.com/d0ugal/mosquitto-exporter/compare/v0.1.1...v0.1.2) (2026-03-24)


### Bug Fixes

* Update module github.com/pelletier/go-toml/v2 to v2.3.0 ([df27f13](https://github.com/d0ugal/mosquitto-exporter/commit/df27f132d0c2f0fc6bd230ad820e4c32622a6f19))

## [0.1.1](https://github.com/d0ugal/mosquitto-exporter/compare/v0.1.0...v0.1.1) (2026-03-23)


### Bug Fixes

* correct mixed spaces/tabs indentation in configureTLS ([dccd155](https://github.com/d0ugal/mosquitto-exporter/commit/dccd1553896bb4efeabbfc64384d9b8fceea6bf5))
* Update dependency go to v1.26.0 ([47a20c5](https://github.com/d0ugal/mosquitto-exporter/commit/47a20c50766f52747f4e6ec355c95881c30a2b42))
* Update dependency go to v1.26.1 ([c8a50c3](https://github.com/d0ugal/mosquitto-exporter/commit/c8a50c344b40eca66a184694e5411e7f53fcd379))
* Update google.golang.org/genproto/googleapis/api digest to 0b37fe3 ([fe53f14](https://github.com/d0ugal/mosquitto-exporter/commit/fe53f14dcd4451e4b6a144ecbbd3f1e45cb2ff78))
* Update google.golang.org/genproto/googleapis/api digest to 2f722ef ([ecb7103](https://github.com/d0ugal/mosquitto-exporter/commit/ecb71031d9b9ccbed610bb694cc7545c33a3fc57))
* Update google.golang.org/genproto/googleapis/api digest to 42d3e9b ([30e6209](https://github.com/d0ugal/mosquitto-exporter/commit/30e6209f91b92d4fc9a24d8bc48ed75914c363cd))
* Update google.golang.org/genproto/googleapis/api digest to 4cfbd41 ([22e73e5](https://github.com/d0ugal/mosquitto-exporter/commit/22e73e57def3f800d8af2514dce6b527e1c6c368))
* Update google.golang.org/genproto/googleapis/api digest to 84a4fc4 ([22b8c0b](https://github.com/d0ugal/mosquitto-exporter/commit/22b8c0bf4e9e358fdf17f27bfa88f22d0eb0049f))
* Update google.golang.org/genproto/googleapis/api digest to a2cb227 ([583a10f](https://github.com/d0ugal/mosquitto-exporter/commit/583a10ff4dd0e79aaf38c8aba9cabac005cc4bfa))
* Update google.golang.org/genproto/googleapis/api digest to a57be14 ([c7e11c3](https://github.com/d0ugal/mosquitto-exporter/commit/c7e11c3c43426897d0fe8c12fdc461bbf9078997))
* Update google.golang.org/genproto/googleapis/api digest to d00831a ([67d790e](https://github.com/d0ugal/mosquitto-exporter/commit/67d790ec657b89d3e6506119ac195849bbdffa71))
* Update google.golang.org/genproto/googleapis/api digest to e3a33c9 ([85e2582](https://github.com/d0ugal/mosquitto-exporter/commit/85e258265837d5fbaf43d49133b9a2e85a1bd225))
* Update google.golang.org/genproto/googleapis/rpc digest to 0b37fe3 ([2ded7cd](https://github.com/d0ugal/mosquitto-exporter/commit/2ded7cd128540cc8876557f562aeba70f1f82d11))
* Update google.golang.org/genproto/googleapis/rpc digest to 2f722ef ([92ea12a](https://github.com/d0ugal/mosquitto-exporter/commit/92ea12a37dde3d3f709ac2fef67bdcf09c1bd13a))
* Update google.golang.org/genproto/googleapis/rpc digest to 42d3e9b ([b1b4fcc](https://github.com/d0ugal/mosquitto-exporter/commit/b1b4fcc222d444741d2c9f906bbe454d8d3603b0))
* Update google.golang.org/genproto/googleapis/rpc digest to 4cfbd41 ([e5de44d](https://github.com/d0ugal/mosquitto-exporter/commit/e5de44ddbe4fef1d39ee7a84e6a2c886cb19ccf7))
* Update google.golang.org/genproto/googleapis/rpc digest to 84a4fc4 ([a7c2224](https://github.com/d0ugal/mosquitto-exporter/commit/a7c222410f91279e3af7fe8da06ff9579c039c33))
* Update google.golang.org/genproto/googleapis/rpc digest to a57be14 ([e693b7a](https://github.com/d0ugal/mosquitto-exporter/commit/e693b7a0f3655b81c248256829ff7dad6b7f3fd9))
* Update google.golang.org/genproto/googleapis/rpc digest to d00831a ([01e13fa](https://github.com/d0ugal/mosquitto-exporter/commit/01e13fa2fc6909177c91728153476de9b9cb620c))
* Update module github.com/bytedance/gopkg to v0.1.4 ([7bfc548](https://github.com/d0ugal/mosquitto-exporter/commit/7bfc548d0f23dd2ed48a4893e05df5f68bafa7ac))
* Update module github.com/d0ugal/promexporter to v1.14.27 ([f050496](https://github.com/d0ugal/mosquitto-exporter/commit/f050496e638b2772095e6f503fb482d62254abd9))
* Update module github.com/gin-gonic/gin to v1.12.0 ([1953ba8](https://github.com/d0ugal/mosquitto-exporter/commit/1953ba863d08b423b5eb982b18da40b326b8f202))
* Update module github.com/goccy/go-json to v0.10.6 ([89325e7](https://github.com/d0ugal/mosquitto-exporter/commit/89325e77fdce507fe297af7533306171f36ccf3b))
* Update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.27.8 ([2dc1b40](https://github.com/d0ugal/mosquitto-exporter/commit/2dc1b4051c4c9f7de136662c42bcb207e8668359))
* Update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.28.0 ([acc4e06](https://github.com/d0ugal/mosquitto-exporter/commit/acc4e0679d71893a2ea79f83614a04b6af5e40d2))
* Update module github.com/klauspost/compress to v1.18.4 ([5b7404c](https://github.com/d0ugal/mosquitto-exporter/commit/5b7404cd00391dedd6c0a8d5b595baba74d11583))
* Update module github.com/klauspost/compress to v1.18.5 ([40a4a5d](https://github.com/d0ugal/mosquitto-exporter/commit/40a4a5d075c9b7087fd63317410967dd2111771c))
* Update module github.com/prometheus/procfs to v0.20.0 ([7f16b1c](https://github.com/d0ugal/mosquitto-exporter/commit/7f16b1c67da82d0d92178558d1d59891fade2ff5))
* Update module github.com/prometheus/procfs to v0.20.1 ([e1747b2](https://github.com/d0ugal/mosquitto-exporter/commit/e1747b2b5a425e71b148a24f5f9339c21c66f975))
* Update module go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin to v0.67.0 ([18b492f](https://github.com/d0ugal/mosquitto-exporter/commit/18b492f4787191666764b54beff462c0aa11eb55))
* Update module go.opentelemetry.io/contrib/instrumentation/runtime to v0.67.0 ([f23c45f](https://github.com/d0ugal/mosquitto-exporter/commit/f23c45ffba792d1ff4132fc6f9abbc7062d9f272))
* Update module go.opentelemetry.io/proto/otlp to v1.10.0 ([ce17372](https://github.com/d0ugal/mosquitto-exporter/commit/ce173725e13506053b6f3720a7aa200471f1af59))
* Update module go.yaml.in/yaml/v2 to v2.4.4 ([bb832ca](https://github.com/d0ugal/mosquitto-exporter/commit/bb832ca8b4d0588e436d66afcbdfcca4247b673b))
* Update module golang.org/x/arch to v0.24.0 ([ec82b84](https://github.com/d0ugal/mosquitto-exporter/commit/ec82b84aa0910f38305bf704259447bf0ac2eeee))
* Update module golang.org/x/arch to v0.25.0 ([d1c09b7](https://github.com/d0ugal/mosquitto-exporter/commit/d1c09b7734e98d62b52b5b4d06918bcc74781333))
* Update module golang.org/x/crypto to v0.48.0 ([8640683](https://github.com/d0ugal/mosquitto-exporter/commit/864068353e6833db1b3ae95fe9c6dfcc78f642d8))
* Update module golang.org/x/crypto to v0.49.0 ([8c16ed1](https://github.com/d0ugal/mosquitto-exporter/commit/8c16ed1b7a07770a1d671b3b4a8540c997c6df8b))
* Update module golang.org/x/net to v0.50.0 ([a086510](https://github.com/d0ugal/mosquitto-exporter/commit/a086510f1da80c1300d70104ae3111c595f6021e))
* Update module golang.org/x/net to v0.51.0 ([9d66fa1](https://github.com/d0ugal/mosquitto-exporter/commit/9d66fa153fc8d4d4d85e89915d6e1ee99becd8d3))
* Update module golang.org/x/net to v0.52.0 ([67631e8](https://github.com/d0ugal/mosquitto-exporter/commit/67631e82ebd652ed4199db57bbf2bb160d903717))
* Update module golang.org/x/sync to v0.20.0 ([dd00b59](https://github.com/d0ugal/mosquitto-exporter/commit/dd00b59fe790739b0a6dd788fc7cfdf2243fe85d))
* Update module golang.org/x/sys to v0.41.0 ([34511a2](https://github.com/d0ugal/mosquitto-exporter/commit/34511a2b3b61efcb8861d6643c68836221b3e645))
* Update module golang.org/x/sys to v0.42.0 ([a5b2c49](https://github.com/d0ugal/mosquitto-exporter/commit/a5b2c49fb4fafd0d1bca8555eceb2f32143d7cb4))
* Update module golang.org/x/text to v0.35.0 ([f936643](https://github.com/d0ugal/mosquitto-exporter/commit/f936643edc88d2566c9f2a94acf6f48c74a64600))
* Update module google.golang.org/grpc to v1.79.0 ([5e73d56](https://github.com/d0ugal/mosquitto-exporter/commit/5e73d565ec8b3097fe475b77a7970812f28b2107))
* Update module google.golang.org/grpc to v1.79.1 ([f3d2f53](https://github.com/d0ugal/mosquitto-exporter/commit/f3d2f533476c35ba3d8b4042a443f95fc85bf9b3))
* Update module google.golang.org/grpc to v1.79.2 ([c46e13f](https://github.com/d0ugal/mosquitto-exporter/commit/c46e13f2cc4c782a3088ae946d8c701a594dbe74))
* Update module google.golang.org/grpc to v1.79.3 ([98ded07](https://github.com/d0ugal/mosquitto-exporter/commit/98ded07278d25e27f3cfe9a63917c0ce8f8678bd))
* Update opentelemetry-go monorepo to v1.41.0 ([f436824](https://github.com/d0ugal/mosquitto-exporter/commit/f4368244d94682a1cae1bc3aa9e218b63edc1bff))
* Update opentelemetry-go monorepo to v1.42.0 ([ec98a8c](https://github.com/d0ugal/mosquitto-exporter/commit/ec98a8cfab988d18354e3b22b2cd7e54516118d6))
* Update opentelemetry-go-contrib monorepo to v0.66.0 ([181d7cb](https://github.com/d0ugal/mosquitto-exporter/commit/181d7cbf761259a0d45d1991caf3a55450e8f943))

## [0.1.0](https://github.com/d0ugal/mosquitto-exporter/compare/v0.0.1...v0.1.0) (2026-02-06)


### Features

* Add connection status and Prometheus naming conventions ([e2db9ba](https://github.com/d0ugal/mosquitto-exporter/commit/e2db9ba6e64ec307caf6660af2f79c7416d71e75))


### Bug Fixes

* check error return from ApplyGenericEnvVars ([9455d7b](https://github.com/d0ugal/mosquitto-exporter/commit/9455d7be9df5250324880473ac8f986e1707b49c))
* Update dependency go to v1.25.7 ([0bbc84a](https://github.com/d0ugal/mosquitto-exporter/commit/0bbc84a9d2fe52e2e88391085b5aa6443ae53b29))
* Update google.golang.org/genproto/googleapis/api digest to 546029d ([ebc3e9f](https://github.com/d0ugal/mosquitto-exporter/commit/ebc3e9f0093f43dee7b83dd2564967255e6ea136))
* Update google.golang.org/genproto/googleapis/api digest to 8636f87 ([f7bd3be](https://github.com/d0ugal/mosquitto-exporter/commit/f7bd3be7c2a529fc2ec9b9b4817552501498afc2))
* Update google.golang.org/genproto/googleapis/api digest to ce8ad4c ([707064f](https://github.com/d0ugal/mosquitto-exporter/commit/707064f6ec02951b444f3502bec102059ec6501d))
* Update google.golang.org/genproto/googleapis/rpc digest to 546029d ([f95a853](https://github.com/d0ugal/mosquitto-exporter/commit/f95a853d6f0434065687cbdacf97ec5e5b584946))
* Update google.golang.org/genproto/googleapis/rpc digest to ce8ad4c ([d3e3426](https://github.com/d0ugal/mosquitto-exporter/commit/d3e34268aa545a41ba9afd1398a75e5b10a7b8d9))
* Update module github.com/d0ugal/promexporter to v1.14.25 ([9aec552](https://github.com/d0ugal/mosquitto-exporter/commit/9aec552f6ca567cf84a1eb13aef4eef0a91fd56c))
* Update module github.com/d0ugal/promexporter to v1.14.26 ([54680f2](https://github.com/d0ugal/mosquitto-exporter/commit/54680f2a638d13fe8f0c07e12de171816ebea954))
* Update module github.com/d0ugal/promexporter to v2 ([07a2074](https://github.com/d0ugal/mosquitto-exporter/commit/07a20741de17d895d84629001c90e46050e67559))
* Update module github.com/eclipse/paho.mqtt.golang to v1.5.1 [SECURITY] ([d62cf0b](https://github.com/d0ugal/mosquitto-exporter/commit/d62cf0b63c6ea8d31407cc57613161d40e2c8d48))
* Update module github.com/gabriel-vasile/mimetype to v1.4.13 ([b13dc66](https://github.com/d0ugal/mosquitto-exporter/commit/b13dc6684241da6625a3480d7c0e9eb12a049d51))
* Update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.27.6 ([0f44c6f](https://github.com/d0ugal/mosquitto-exporter/commit/0f44c6f9f22a38e0e15e02cd61e399c9cc619372))
* Update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.27.7 ([aab6352](https://github.com/d0ugal/mosquitto-exporter/commit/aab6352161f6ea3f4a6ed07134345013be526cc8))
* Update opentelemetry-go monorepo to v1.40.0 ([696a829](https://github.com/d0ugal/mosquitto-exporter/commit/696a829bbf5cbf6c3eb9f3227761499778826dee))
* Update opentelemetry-go-contrib monorepo to v0.65.0 ([e083ff3](https://github.com/d0ugal/mosquitto-exporter/commit/e083ff3c337bafd2ec008f9b0b1952eba4bad0cc))
* use published promexporter version instead of local replace ([e23913e](https://github.com/d0ugal/mosquitto-exporter/commit/e23913ed5bf0eb9562d5b78be296c84a5551ddf0))
