# Changelog: ps5-update

## Unreleased

- 2026-11-02: first cut. `GET /update/ps4/list/<region>/ps4-updatelist.xml` and a catch-all under
  `GET /update/ps5/` return a list whose version is the one the console reports (query `version`,
  `sysver`, `sys_ver`, `fw`, `v`) or `PS5_UPDATE_VERSION` (default 13.60); no image, no PUP ever.
  Every request is logged with host, path and query. Tests with httptest. Real PS5 paths unverified;
  not deployed, no tag.
