/*
Copyright © contributors to CloudNativePG, established as
CloudNativePG a Series of LF Projects, LLC.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.

SPDX-License-Identifier: Apache-2.0
*/

package config

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("URI / standalone mode database line", func() {
	It("builds a pgbouncer line from a postgresql URL", func() {
		line, err := buildDatabasesLineFromConnectionString(
			"postgresql://myuser@db.example.com:5433/appdb?sslmode=verify-full",
		)
		Expect(err).ToNot(HaveOccurred())
		Expect(line).To(Equal("* = host=db.example.com port=5433 dbname=appdb user=myuser"))
	})

	It("defaults host, port, and database when omitted", func() {
		line, err := buildDatabasesLineFromConnectionString("postgres://localhost")
		Expect(err).ToNot(HaveOccurred())
		Expect(line).To(HavePrefix("* = host="))
		Expect(line).To(ContainSubstring("port=5432"))
	})

	It("extracts sslmode from query string", func() {
		Expect(extractSSLModeFromConnectionString("postgres://h:5432/db?sslmode=disable")).To(Equal("disable"))
	})

	It("extracts sslmode from key=value DSN", func() {
		Expect(extractSSLModeFromConnectionString("host=db port=5432 dbname=p sslmode=prefer")).To(Equal("prefer"))
	})
})
