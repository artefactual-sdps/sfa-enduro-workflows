# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog], and this project adheres to
[Semantic Versioning]. Numbers in parentheses are related issues or pull
requests.

## [Unreleased]

### Added

- Allow configuring preprocessing and poststorage workflow activity timeouts
  ([#300])

### Changed

- Increase the default "Submit metadata to APIS" activity timeout from 5
  minutes to 1 hour ([#300])

## [0.27.0] - 2026-12-10

- Support ACTAPro OIDC "ad" grant type ([#292])

## [0.26.0] - 2026-11-19

- Prefer UpdatedAreldaMetadata.xml for APIS tasks ([#287])

## [0.25.2] - 2026-10-23

No functional changes.

## [0.25.1] - 2026-10-22

No functional changes.

## [0.25.0] - 2026-10-20

### Fixed

- Recover from expired or revoked ACTApro refresh tokens ([#229])

### Added

- Full DIP creation and delivery workflow implementation ([#229])
- Include `deleted` status and `expires_at` field for DIPs ([#229])

### Changed

- Rename DIP status from `done` to `stored` ([#229])

## [0.24.0] - 2026-09-24

### Fixed

- Prozess_Digitalisierung_PREMIS.xml path in PREMIS XML ([#255])

### Added

- Initial SFA DIPs service implementation ([#229])

## [0.23.0] - 2026-08-24

### Fixed

- Preserve payload modification times ([#246])

## [0.22.0] - 2026-08-14

### Fixed

- Allow files in the SIP content directory ([#233])

## [0.21.0] - 2026-08-10

### Fixed

- Don't move Prozess_Digitalisierung_PREMIS.xml ([#241])

## [0.20.0] - 2026-07-15

### Added

- Restore legacy AIS bundle poststorage workflow ([#222])
- Handle APIS default values failure ([#173])

### Changed

- Include child workflow user email in APIS requests ([#173])
- Use a shared bagit-gython validator and add configuration ([#230])

### Removed

- Duplicate SIP check from preprocessing workflow ([#106])

## [0.19.0] - 2026-05-14

### Added

- Carry APIS metadata to poststorage workflow ([#174])
- Add APIS import run delivery to poststorage ([#174])

### Changed

- Simplify worker and workflows config ([#202])

### Removed

- AIS search metadata bundle creation and storage ([#174])

## [0.18.0] - 2026-05-01

### Added

- Check for the correct extraction directory name ([#169])
- Add human decision request to APIS integration ([#173])

### Fixed

- Allow disabling timeout for APIS client ([#173])

## [0.17.0] - 2026-03-27

### Added

- Initial APIS integration in preprocessing workflow ([#173])

## [0.16.0] - 2026-02-10

### Fixed

- Update activity options timeouts ([#171])

## [0.15.0] - 2025-12-03

### Added

- Metadata schema version check to "Verify SIP manifest" task ([#164])

## [0.14.0] - 2025-10-01

### Changed

- Rename the disallowed and validate file format activities ([#141])

## [0.13.0] - 2025-06-27

### Fixed

- Conditionally add file validator PREMIS agents ([#152])
- Validate checksums with case insensitivity ([#157])

## [0.12.0] - 2025-05-01

### Fixed

- Bag validation when running concurrent workflows ([#144])

## [0.11.0] - 2025-04-02

### Fixed

- Don't add inapplicable veraPDF PREMIS events ([#118])
- Increase timeouts to get AIP path from AMSS ([#126])

### Changed

- Get veraPDF version dynamically ([#118])
- Don't check file formats for migrated SIPs ([#135])
- Improve content and system error messages ([#43])

### Added

- SIP name validation ([#122])

## [0.10.0] - 2025-02-27

### Added

- Add PREMIS event and agent for file validation ([#118])

## [0.9.0] - 2025-02-13

### Changed

- Improve empty directory error message ([#108])
- Improve invalid character error message ([#109])

## [0.8.0] - 2025-01-29

### Added

- Fail structure validation if any directory is empty ([#108])
- Detect invalid characters in file/dir names ([#109])

## [0.7.0] - 2025-01-17

### Changed

- Expect compressed SIPs from Enduro parent workflow ([#106])

### Added

- Persistence package for MySQL database ([#106])
- Check if SIP has already been ingested ([#106])

## [0.6.0] - 2025-01-09

### Added

- veraPDF validation of PDF/A files ([#63])
- BagIt SIPs support and validation ([#93], [#94] and [#97])
- Logical metadata PREMIS file support and validation ([#98])

## [0.5.0] - 2024-11-29

### Fixed

- Note for identifier.json creation task ([#74])
- Born Digital AIPs identification ([#79] and [#90])
- Use relative paths in metadata validation errors ([#87])

### Added

- PREMIS creation task to preprocessing workflow result ([#73])
- Support for SHA-1, SHA-256, and SHA-512 checksums in manifest ([#88])

## [0.4.0] - 2024-11-15

### Changed

- Metadata files are combined into one in the AIS workflow ([#77])
- AIS workflow is started by Enduro instead of AMSS and the API server ([#78])

### Removed

- API server used for AIS integration AMSS post-store callback ([#78])

## [0.3.0] - 2024-10-29

### Changed

- Don't rename Prozess_Digitalisierung_PREMIS.xml ([#58])
- Use relative paths in error messages ([#59])

## [0.2.0] - 2024-10-23

### Changed

- Use xmllint to validate SIP manifests ([#39])
- Read allowed file formats from a CSV file ([#60])

### Added

- [xmllint](https://linux.die.net/man/1/xmllint) dependency ([#39])

### Removed

- Python and lxml dependency ([#39])

## [0.1.0] - 2024-09-19

Initial release.

[unreleased]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.27.0...HEAD
[0.27.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.26.0...v0.27.0
[0.26.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.25.2...v0.26.0
[0.25.2]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.25.1...v0.25.2
[0.25.1]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.25.0...v0.25.1
[0.25.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.24.0...v0.25.0
[0.24.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.23.0...v0.24.0
[0.23.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.22.0...v0.23.0
[0.22.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.21.0...v0.22.0
[0.21.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.20.0...v0.21.0
[0.20.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.19.0...v0.20.0
[0.19.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.18.0...v0.19.0
[0.18.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.17.0...v0.18.0
[0.17.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.16.0...v0.17.0
[0.16.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.15.0...v0.16.0
[0.15.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.14.0...v0.15.0
[0.14.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.13.0...v0.14.0
[0.13.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/artefactual-sdps/sfa-enduro-workflows/releases/tag/v0.1.0
[#300]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/300
[#292]: https://github.com/artefactual-sdps/sfa-enduro-workflows/pull/292
[#287]: https://github.com/artefactual-sdps/sfa-enduro-workflows/pull/287
[#255]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/255
[#246]: https://github.com/artefactual-sdps/sfa-enduro-workflows/pull/246
[#241]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/241
[#233]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/233
[#230]: https://github.com/artefactual-sdps/sfa-enduro-workflows/pull/230
[#229]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/229
[#222]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/222
[#202]: https://github.com/artefactual-sdps/sfa-enduro-workflows/pull/202
[#174]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/174
[#173]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/173
[#171]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/171
[#169]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/169
[#164]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/164
[#157]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/157
[#152]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/152
[#144]: https://github.com/artefactual-sdps/sfa-enduro-workflows/pull/144
[#141]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/141
[#135]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/135
[#126]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/126
[#122]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/122
[#118]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/118
[#109]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/109
[#108]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/108
[#106]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/106
[#98]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/98
[#97]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/97
[#94]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/94
[#93]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/93
[#90]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/90
[#88]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/88
[#87]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/87
[#79]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/79
[#78]: https://github.com/artefactual-sdps/sfa-enduro-workflows/pull/78
[#77]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/77
[#74]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/74
[#73]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/73
[#63]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/63
[#60]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/60
[#59]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/59
[#58]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/58
[#43]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/43
[#39]: https://github.com/artefactual-sdps/sfa-enduro-workflows/issues/39
[keep a changelog]: https://keepachangelog.com/en/1.1.0
[semantic versioning]: https://semver.org/spec/v2.0.0.html
