# Changelog

All notable changes in argo-web-api project are documented here

## [v1.14.6] - (2026-12-07)

## Added:
- ARGO-6032 Add fname in local data ([#809](https://github.com/ARGOeu/argo-web-api/pull/809))
- ARGO-6021 local data: add multiple supergroup a/r data refs ([#807](https://github.com/ARGOeu/argo-web-api/pull/807))

## Changed:
- ARGO-6052 update action for recomputations ([#813](https://github.com/ARGOeu/argo-web-api/pull/813))

## Fixed:
- ARGO-6085 Fix granularity concurrency request bug ([#821](https://github.com/ARGOeu/argo-web-api/pull/821))

## [v1.14.5] - (2026-11-03)

### Changed:

- ARGO-5996 update to golang 1.27 ([#799](https://github.com/ARGOeu/argo-web-api/pull/799))

### Fixed:

- ARGO-6001 code quality fixes and cleanup: error checks, simplificatio… ([#798](https://github.com/ARGOeu/argo-web-api/pull/798))
- ARGO-6000 add missing keyed fields in struct literals for better code… ([#797](https://github.com/ARGOeu/argo-web-api/pull/797))
- ARGO-5999 testing: fix parallel test db name collisions ([#796](https://github.com/ARGOeu/argo-web-api/pull/796))
- ARGO-5990 Fix: resolve endpoint and group topology dates independentl… ([#792](https://github.com/ARGOeu/argo-web-api/pull/792))

## [v1.14.4] - (2026-10-21)

### Added:

- ARGO-5411 Migrate to mongo driver v2([#784](https://github.com/ARGOeu/argo-web-api/pull/784))
- ARGO-5932 Add latest metric data call without specifing group type ([#772](https://github.com/ARGOeu/argo-web-api/pull/772))
- ARGO-5879 Add v5 status metric details api call ([#763](https://github.com/ARGOeu/argo-web-api/pull/763))
- ARGO-5841 Provide api call that returns status timelines for all endp… ([#755](https://github.com/ARGOeu/argo-web-api/pull/755))
- ARGO-5788 Provide monitoring capability metrics according to spec ([#754](https://github.com/ARGOeu/argo-web-api/pull/754))
- ARGO-5795 provide new status related calls ([#743](https://github.com/ARGOeu/argo-web-api/pull/743))
- ARGO-5770 list a/r results for service types ([#741](https://github.com/ARGOeu/argo-web-api/pull/741))
- ARGO-5730 provide new api calls for endpoint a/r results ([#733](https://github.com/ARGOeu/argo-web-api/pull/733))
- ARGO-5716 Provide new calls to retrieve a/r results for supergroups a… ([#732](https://github.com/ARGOeu/argo-web-api/pull/732))
- ARGO-5579 Add public reports to local env data ([#726](https://github.com/ARGOeu/argo-web-api/pull/726))
- ARGO-5579 Support public reports ([#721](https://github.com/ARGOeu/argo-web-api/pull/721))
- ARGO-5548 add v4 endpoints to serve group results and statuses ([#717](https://github.com/ARGOeu/argo-web-api/pull/717))
- ARGO-5480 Add latest status data for all groups/reports in local env ([#712](https://github.com/ARGOeu/argo-web-api/pull/712))
- ARGO-5532 Introduce summary capability. Add ability to target specifi… ([#713](https://github.com/ARGOeu/argo-web-api/pull/713))
- ARGO-5519 Support eosc-service-catalog connector in feeds topology ([#704](https://github.com/ARGOeu/argo-web-api/pull/704))
- ARGO-5490 Add support for connector component to issue credentials ([#692](https://github.com/ARGOeu/argo-web-api/pull/692))

### Changed:

- ARGO-5563 Make local dummy datasets more consistent between scores an… ([#719](https://github.com/ARGOeu/argo-web-api/pull/719))
- ARGO-5702 Unset node report when a tenant is unset from node ([#731](https://github.com/ARGOeu/argo-web-api/pull/731))


## [v1.14.3] - (2026-03-26)

### Added:

- ARGO-5476 Support force parameter to overwright existing topology ite… ([#683](https://github.com/ARGOeu/argo-web-api/pull/683))
- ARGO-5450 add dummy tenant data in docker env ([#680](https://github.com/ARGOeu/argo-web-api/pull/680))
- ARGO-5406 add node endpoint that provides availability capability ([#677](https://github.com/ARGOeu/argo-web-api/pull/677))
- ARGO-5403 Support nodes in tenants and node reports ([#674](https://github.com/ARGOeu/argo-web-api/pull/674))
- ARGO-5346 - add tenant readiness support ([#662](https://github.com/ARGOeu/argo-web-api/pull/662))
- ARGO-5323 Allow component admins to refresh access keys for their int… ([#659](https://github.com/ARGOeu/argo-web-api/pull/659))
- ARGO-5315 Dockerize local dev argo-web-api ([#653](https://github.com/ARGOeu/argo-web-api/pull/653))
- ARGO-5321 Create api calls for isolated updates to tenant db conf and… ([#658](https://github.com/ARGOeu/argo-web-api/pull/658))
- ARGO-5316 Add API call to update just the info part of a tenant def ([#657](https://github.com/ARGOeu/argo-web-api/pull/657))

### Changed:

- ARGO-5449 Refactor mechanism to set/unset tenant as a node ([#679](https://github.com/ARGOeu/argo-web-api/pull/679))
- ARGO-5347 Allow super admins to access tenant results by selecting te… ([#665](https://github.com/ARGOeu/argo-web-api/pull/665))


### Fixed:

- ARGO-5447 Node endpoints minor fixes ([#678](https://github.com/ARGOeu/argo-web-api/pull/678))
- ARGO-5434 Handle tenants that don't have db configuration yet ([#676](https://github.com/ARGOeu/argo-web-api/pull/676))
- ARGO-5353 Fix doc issues regarding integrations ([#664](https://github.com/ARGOeu/argo-web-api/pull/664))


## [v1.14.2] - (2025-11-27)

### Changed:
- ARGO-5195 Update go deps (mongo/crypto) and docusaurus ([#639](https://github.com/ARGOeu/argo-web-api/pull/639))
- ARGO-5141 Fix supergroup daily aggregation result to default to 0 for… ([#633](https://github.com/ARGOeu/argo-web-api/pull/633))
- Updates and Trivy ([#626](https://github.com/ARGOeu/argo-web-api/pull/626))

## [v1.14.1] - (2025-09-15)

### Changed:
- ARGO-5108 Finalise healthcheck docs ([#615](https://github.com/ARGOeu/argo-web-api/pull/615))
- dep update @mdx-js/react from 3.1.0 to 3.1.1 ([#614](https://github.com/ARGOeu/argo-web-api/pull/614))
- dep update testify v1.11.1 ([#613](https://github.com/ARGOeu/argo-web-api/pull/613))
- ARGO-5096 update to golang 1.25 - bump deps crypto and mongodriver ([#608](https://github.com/ARGOeu/argo-web-api/pull/608))

## [v1.14.0] - (2025-07-24)

### Added:
- AO-910 Docs add cc info in footer ([#539](https://github.com/ARGOeu/argo-web-api/pull/539))
- Create LICENSE ([#540](https://github.com/ARGOeu/argo-web-api/pull/540))
- Create LICENCE ([#569](https://github.com/ARGOeu/argo-web-api/pull/569))
- ARGO-5002 Support applied status recomputations ([#571](https://github.com/ARGOeu/argo-web-api/pull/571))
- add documentation for POST recomputations ([#579](https://github.com/ARGOeu/argo-web-api/pull/579))
- ARGO-5071 Add CHANGELOG.md ([#588](https://github.com/ARGOeu/argo-web-api/pull/588))
- ARGO-5073 Add support for consistency check ([#589](https://github.com/ARGOeu/argo-web-api/pull/589))

### Fixed:
- Fix metric-details filter by service regression ([#568](https://github.com/ARGOeu/argo-web-api/pull/568))

### Changed:
- AO-909 upgrade to docusaurus 3.x ([#541](https://github.com/ARGOeu/argo-web-api/pull/541))
- Update jenkinsfile node image for doc building ([#542](https://github.com/ARGOeu/argo-web-api/pull/542))
- Update to golang 1.22 and mongodb 6.0 ([#543](https://github.com/ARGOeu/argo-web-api/pull/543))

## [v1.13.3](https://github.com/ARGOeu/argo-web-api/releases/tag/v1.13.3) - (2023-05-10)

### Added:
- ARGO-4207 provide automatically combined endpoints in topology of combined tenants
- ARGO-4208 Provide automatically combined groups in topology of combined tenants
- ARGO-4209 Provide automatically combined service types in topology of combined tenants

## [v1.13.2](https://github.com/ARGOeu/argo-web-api/releases/tag/v1.13.2) - (2023-02-28)

### Added:
- ARGO-4206 Add filter by service type when requesting metric results 

### Fixed:
- ARGO-4226 In recomputations fix support for exclude monitoring source


## v[1.13.1](https://github.com/ARGOeu/argo-web-api/releases/tag/v1.13.1) - (2023-02-02)


### Added:
- ARGO-4185 Add title field to service types
- ARGO-4096 Daily issues per group

### Fixed:
- ARGO-4124 Fix regression issue with missing date field in supergroup monthly query


## [v1.13.0](https://github.com/ARGOeu/argo-web-api/releases/tag/v1.13.0) - (2022-11-07)

### Added:
- ARGO-4089 support OPTIONS for api v3 calls using resource-ids
- ARGO-4048 add additional tags field list of service types
- ARGO-4078 Implement api/v3 call to serve endpoint ar results by resource id
- ARGO-4026 api v3 call to get status results by resource id

### Changed:
- ARGO-3960 Update to docusaurus v.2.0. Add search plugin. Spellcheck docs

### Fixed:
- ARGO-4087 Fix date validation in api/v3 A/R calls
- ARGO-4084 Fix v3 ar results by resource-id call



## [v1.12.0](https://github.com/ARGOeu/argo-web-api/releases/tag/v1.12.0) - (2022-06-09)

### Added:
- ARGO-3874 Add info on the report about what is computed (ar,status,trends)
- ARGO-3750 Implement api v3 call to list status timelines for servicegroups and endpoints
- ARGO-3702 Add list of available services types per tenant
- ARGO-3645 Serve a/r results for top level groups in v3 of api

### Fixed:
- ARGO-3690 Provide proper not found response when requesting details about a metric results that doesn't exist

### Changed: 
- ARGO-3850 Fix status v3 grouping issue for endpoints that belong to multiple groups
- ARGO-3802 Display api v3 status results in sorted order. Add parameter for display latest status results. Make start end time optional


## [v1.11.0](https://github.com/ARGOeu/argo-web-api/releases/tag/v1.11.0) - (2022-04-06)

### Added:
- ARGO-3408 Serve threshold flag trough web-api
- ARGO-3532 Serve tag trends for flapping items
- ARGO-3533 Serve status metric trends by tag
- ARGO-3534 Support exclude metrics in recomputations
- ARGO-3458 Serve metric details per report
- ARGO-3377 Add negative operator in topology filtering
- ARGO-3432 Show threshold rule applied in status metric timelines
- ARGO-3433 display threshold result rules in low level metric results
- ARGO-3423 Add list of metric to tags mappings
- Support combined tenant data feeds
- ARGO-3320 Provide info url when available for host through metrics results
- ARGO-3281 create status trends for endpoint groups
- ARGO-3280 create status trends view for services
- ARGO-3279 Create Endpoint status trends view
- ARGO-3280 create status trends view for services
- ARGO-3279 Create Endpoint status trends view

### Fixed:
- ARGO-3657 Fix docs to correctly display metric/tags docs in sidebar
- ARGO-3452 Fix threshold rule applied field value in status metrics
- ARGO-3269 Fix empty downtime response

### Changed:
- changed events with duration_in_minutes in trends section
- ARGO-3581 Remove support for TLS 1.0 and 1.1


## [v1.10.0](https://github.com/ARGOeu/argo-web-api/releases/tag/v1.10.0) - 2021-09-02

### Added:
- ARGO-3197 Display status trend results for metrics
- ARGO-3193 Add monthly granularity option over flapping trends
- ARGO-3186 Show flapping trends over range of time
- ARGO-3077 Display group flapping trends
- ARGO-3076 Display service flapping trends
- ARGO-3075 Display endpoint flapping trends 
- ARGO-3074 Display metric flapping trends 
- ARGO-2885 Add notification information to topology items
- ARGO-2724 Introduce topology tags/values method 

### Fixed:
- ARGO-3269 Fix empty downtime response
- ARGO-3241 close mongodb sessions in recomputation handlers
- ARGO-3225 Fix endpoint group type filtering by report
- ARGO-3161 Fix issue with multiple values filtering in tags

### Changed:
- ARGO-3265 Return exact date downtime instead of close to date
- ARGO-2880 Connect specific weight datasets to each report


## [v1.9.2](https://github.com/ARGOeu/argo-web-api/releases/tag/v1.9.2) - (2020-12-16)

### Added:
- ARGO-2703 Implement filter recomputations by date and report
- ARGO-2630 Implement weights feed resource
- ARGO-2558 Show list of problematic endpoints
- ARGO-2594 Get user information
- ARGO-2593 List tenant users
- ARGO-2475 Remove user
- ARGO-2476 Refresh User's token
- ARGO-2474 Update user in tenant
- ARGO-2473 Tenant create user
- ARGO-2509 Provide topology feed parameters
- ARGO-2503 Provide postman tests for results

### Fixed:
- ARGO-2690 Minor fixes and cleanups in weights resource
- ARGO-2599 Update to latest docusaurus Minor fixes in topology/downtime docs
- ARGO-2572 Fix feeds routing issue

### Changed:
- ARGO-2651 Remove name,id namespacing from daily downtimes
- ARGO-2570 Migrate argo-web-api docs to docusaurus2


## [v1.9.1](https://github.com/ARGOeu/argo-web-api/releases/tag/v1.9.1) - (2020-07-08)

### Added:
- ARGO-2305 Flat list of status results by metric type
- ARGO-2228 Add flat list for status endpoint results
- ARGO-2227 Feature: argo-web-api provide flat endpoint list a/r
- ARGO-2250 Display extra information from endpoint topology in endpoint status results
- ARGO-2249 Add description field to metric profiles
- ARGO-2226 Display additional endpoint information when available in endpoint a/r results
- ARGO-2238 Support composite filters in topology

### Fixed: 
- ARGO-2418 Fix threshold profile update name unique check
- ARGO-2274 Fix date input validation checks in historic profiles
- DEVOPS-111 Add clean workspace post build step
- DEVOPS-54 Build each stage in different container
- DEVOPS-67 Jenkinsfile environmental variable is not being interpreted
- DEVOPS-59 Generate argo-web-api swagger docs

## [v1.9.0](https://github.com/ARGOeu/argo-web-api/releases/tag/v1.9.0) - (2020-03-26)

### Added:
- ARGO-2187 Use report topology to filter endpoint items 
- ARGO-2188 Use report's filter tags field to filter endpoint topology by tags 
- ARGO-2234 Apply  sort order by id when listing multiple historic profiles
- ARGO-2192 Use report's filter tags field to automatically filter group topology
- ARGO-2181 Use report topology option to filter group topology
- ARGO-2190 Support tags filtering when listing group topology
- ARGO-2186 Support tags filtering in endpoint topology
- ARGO-2189 Support basic filtering when listing group topology
- ARGO-2185 Support basic filtering when listing endpoint topology
- ARGO-2106 Delete group topology
- ARGO-2112 List group topology per day
- ARGO-2110 Insert group topology list per day
- ARGO-2109 Delete endpoint topology for specific date
- ARGO-2108 List Endpoint topology per day
- ARGO-2106 Insert Endpoint Group Topology per day
- ARGO-2161 Add topology feed parameters to tenant configuration
- ARGO-2137 Add historic versioning to downtimes resources
- ARGO-2101 Create Downtime resource ARGO-2102 List all downtime resources 
- ARGO-2103 Delete specific downtime resource 
- ARGO-2104 Update downtime resource
- ARGO-2098 Implement weights resource with CRUD functionality
- ARGO-2099 Add historic versioning to weights resources
- ARGO-2098 Implement weights resource with CRUD functionality
- ARGO-2088 Add historic functionality for thresholds profiles
- ARGO-2001 Add history functionality for aggregation profiles
- ARGO-2002 Add History for operations profiles
- ARGO-2000 Add history functionality for metric profiles
- ARGO-2002 Add History for operations profiles
- ARGO-2098 Implement weights resource with CRUD functionality
- ARGO-2002 Add History for operations profiles
- ARGO-2002 Add history functionality for ops profiles


### Fixed: 
- ARGO-2184 Fix db reference name in package latest unittest
- ARGO-2142 Fix double routing prefixes for weights and downtimes. Fix 404 response when lists empty
- ARGO-2125 Fix regression of returning 404 when profile list were empty

### Changed:
- ARGO-2183 Change topology stats signature path


## [v1.8.1](https://github.com/ARGOeu/argo-web-api/releases/tag/v1.8.1) - (2019-11-15)

### Fixed:
- ARGO-2059 Fix latest strict result order by time instead of group name
- ARGO-2057 Fix latest results strict mode to honor limit & filter parameters
- ARGO-2058 Set strict=false by default in latest results call


## [v1.8.0](https://github.com/ARGOeu/argo-web-api/releases/tag/v1.8.0) - (2019-11-04)

### Added:
- ARGO-2038 Add version information to binary
- ARGO-2005 add extra information to tenants
- ARGO-2004 add extra information to reports
- ARGO-2003 Add a tenant list for web ui admin users
- ARGO-1997 Change recomputation status through web-api
- ARGO-1996 create recomputation: allow setting up recomputation requester name/email
- ARGO-1964 Return all daily metric data for specific host and date
- ARGO-1747 API Call - Get user by ID
- ARGO-1744 Add UUID for tenant's users

### Changed:
- ARGO-1727 Update the latest api call to be able to only return the latest entry
- ARGO-1983 Add filter param to return metric result list
- ARGO-1958 Fix add end of day point in multiple status timelines


## [v1.7.9](https://github.com/ARGOeu/argo-web-api/releases/tag/v1.7.9) - (2019-03-22)

### Added:
- ARGO-1438 Implement tenant general status
- ARGO-1680 serve endpoint a/r results

### Changed:
- ARGO-1455 - Migrate to golang/dep tool


## [v1.7.8](https://github.com/ARGOeu/argo-web-api/releases/tag/v1.7.8) - (2018-11-12)

### Added:
- ARGO-1388 Api call update tenant name field

### Changed:
- ARGO-1435 Fix configuration_profile json field in tenant status call
