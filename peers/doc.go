// Package peers plays the parties that a CSMS or a station talks to in the
// stories of OCPP 2.1, next to each other:
//
//   - The e-mobility service provider of ISO 15118. [NewContracts] makes two
//     contract certificates below a V2G root, one valid and one revoked.
//     [Contracts.Responder] is their OCSP responder (use cases C07 and M06).
//   - A log server. [NewLogServer] takes the files that a station uploads, only
//     with the user and the password that it expects (use case N01).
//
// [Contracts.Values] and [LogValues] give Octane the values that change with
// each run: Octane takes them with its flag --values-file.
//
// It protects nothing, and is for tests only.
package peers
