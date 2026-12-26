// Package citrineosv1 implements Octane's control contract for CitrineOS
// v1.5.1, which speaks OCPP 2.0.1 only.
//
// That version has an official OCPP 2.0.1 certificate. The rig runs it to check
// what `octane score` says about certificates. The adapter of the current
// CitrineOS is in github.com/evcorehq/octane-adapters.
//
// [Target] does each operator step with the REST API of CitrineOS:
//
//   - password: POST /data/configuration/password
//   - organizationName: PUT /data/monitoring/variableAttribute
//   - BootNotification answer: PUT /data/configuration/boot
//   - id token: PUT /data/evdriver/authorization
//   - command: POST /ocpp/<module>/<action>
//
// CitrineOS v1.5.1 has no API that creates a station. Target adds it to the
// database of the rig, through the schema API of a Hasura engine. So this
// package is for a test database only.
package citrineosv1
