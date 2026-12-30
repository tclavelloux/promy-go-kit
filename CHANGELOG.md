# Changelog

## [1.2.0](https://github.com/tclavelloux/promy-go-kit/compare/v1.1.1...v1.2.0) (2026-12-30)


### Features

* **fxgomysqlserver:** add in-memory MySQL test module on Go 1.27 ([#26](https://github.com/tclavelloux/promy-go-kit/issues/26)) ([f97a7f7](https://github.com/tclavelloux/promy-go-kit/commit/f97a7f7735386552ef861759823b8cc748280d83))


### Build System

* **deps:** bump the gomod group with 10 updates ([#21](https://github.com/tclavelloux/promy-go-kit/issues/21)) ([b33cf01](https://github.com/tclavelloux/promy-go-kit/commit/b33cf01b6c391fcacd0601b65c9f6a88f5251972))
* **deps:** bump the gomod group with 14 updates ([#18](https://github.com/tclavelloux/promy-go-kit/issues/18)) ([ab40182](https://github.com/tclavelloux/promy-go-kit/commit/ab40182c85fa2ee0c06d7a80278de229d713c339))
* **deps:** bump the gomod group with 3 updates ([#25](https://github.com/tclavelloux/promy-go-kit/issues/25)) ([52b50e8](https://github.com/tclavelloux/promy-go-kit/commit/52b50e87f1519a563f508466d0981bb1eb82d91d))
* **deps:** bump the gomod group with 5 updates ([#23](https://github.com/tclavelloux/promy-go-kit/issues/23)) ([8c166cf](https://github.com/tclavelloux/promy-go-kit/commit/8c166cf1af2140d5c266d5adcdf03c410deb044d))


### Continuous Integration

* **governance:** adopt hooks/v1.25.0 and ignore dolthub/vitess in dependabot ([#19](https://github.com/tclavelloux/promy-go-kit/issues/19)) ([886353e](https://github.com/tclavelloux/promy-go-kit/commit/886353ed11e5427711dcb4c12f933239e5e057c5))


### Documentation

* refresh README and HOWTO ([#22](https://github.com/tclavelloux/promy-go-kit/issues/22)) ([8faba36](https://github.com/tclavelloux/promy-go-kit/commit/8faba36f7e2b6c32c2aad622c06411a36ede7a25))


### Miscellaneous

* **lint:** enable zerologlint, noctx and forbidigo ([#24](https://github.com/tclavelloux/promy-go-kit/issues/24)) ([757c096](https://github.com/tclavelloux/promy-go-kit/commit/757c096842960e61641c013108b1703fc82730b2))

## [1.1.1](https://github.com/tclavelloux/promy-go-kit/compare/v1.1.0...v1.1.1) (2026-12-11)


### Bug Fixes

* **deps:** patch GO-2026-7049, GO-2026-7051, GO-2026-7052 ([#17](https://github.com/tclavelloux/promy-go-kit/issues/17)) ([a37f6b0](https://github.com/tclavelloux/promy-go-kit/commit/a37f6b0038fb6fa403fbe6bf1e12087828318484))


### Build System

* **deps:** bump the gomod group with 22 updates ([#15](https://github.com/tclavelloux/promy-go-kit/issues/15)) ([fc4f2f8](https://github.com/tclavelloux/promy-go-kit/commit/fc4f2f80a5207139f3f37b5dc7efda43fd0f3934))


### Continuous Integration

* **governance:** adopt hooks/v1.24.0 and the reusable gitleaks workflow ([#16](https://github.com/tclavelloux/promy-go-kit/issues/16)) ([ca8c9d6](https://github.com/tclavelloux/promy-go-kit/commit/ca8c9d6862cc0329ac02c3c5e9b9020afeb17c26))


### Miscellaneous

* **pre-commit:** adopt hooks/v1.21.0 and go-test-coverage 2.23.1 ([#14](https://github.com/tclavelloux/promy-go-kit/issues/14)) ([7c7e814](https://github.com/tclavelloux/promy-go-kit/commit/7c7e81495675d75f9863800bcda16fbf0f552c0d))
* **pre-commit:** bump governance hooks to hooks/v1.20.0 ([#12](https://github.com/tclavelloux/promy-go-kit/issues/12)) ([90d7179](https://github.com/tclavelloux/promy-go-kit/commit/90d71797e28ba301f75b42eb2bc4f192b8a814c3))

## [1.1.0](https://github.com/tclavelloux/promy-go-kit/compare/v1.0.1...v1.1.0) (2026-11-30)


### Features

* **echoauth:** add shared Firebase and API-key Echo authentication ([#10](https://github.com/tclavelloux/promy-go-kit/issues/10)) ([d7d3046](https://github.com/tclavelloux/promy-go-kit/commit/d7d3046fa2a9502a851cc7074c2fce3816b51fc9))

## [1.0.1](https://github.com/tclavelloux/promy-go-kit/compare/v1.0.0...v1.0.1) (2026-11-24)


### Build System

* **deps:** bump the gomod group with 14 updates ([#5](https://github.com/tclavelloux/promy-go-kit/issues/5)) ([2a35d20](https://github.com/tclavelloux/promy-go-kit/commit/2a35d2061e20c9f59201f42bcd61ecf30e2b096f))


### Documentation

* **readme:** define the library as the code two or more Go repositories share ([#8](https://github.com/tclavelloux/promy-go-kit/issues/8)) ([15a2d35](https://github.com/tclavelloux/promy-go-kit/commit/15a2d35700e95ecb5a4f04d3b4a1802914af3faf))
* refresh README and HOWTO ([#6](https://github.com/tclavelloux/promy-go-kit/issues/6)) ([2d749cf](https://github.com/tclavelloux/promy-go-kit/commit/2d749cfbdc96e3fd953a5d597061bd328d66a711))

## 1.0.0 (2026-11-22)


### Features

* **fxotlphttp:** export Yokai traces over OTLP/HTTP from standard env vars ([#3](https://github.com/tclavelloux/promy-go-kit/issues/3)) ([4983eda](https://github.com/tclavelloux/promy-go-kit/commit/4983edabcc990a9eaea0659dfde769e6ed22eef2))


### Build System

* **deps:** bump the gomod group with 5 updates ([#1](https://github.com/tclavelloux/promy-go-kit/issues/1)) ([0fe8e27](https://github.com/tclavelloux/promy-go-kit/commit/0fe8e27eb16ae5be47c4145f68e45f22885988af))

## Changelog
