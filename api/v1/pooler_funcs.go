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

package v1

import (
	corev1 "k8s.io/api/core/v1"
)

// IsClusterMode returns true when the Pooler targets a CloudNativePG Cluster
// (spec.cluster.name is set). Mutually exclusive with IsURIMode.
func (in *Pooler) IsClusterMode() bool {
	return in.Spec.Cluster != nil && in.Spec.Cluster.Name != ""
}

// IsURIMode returns true when the Pooler uses a Secret-held PostgreSQL URI and
// no Cluster resource. Mutually exclusive with IsClusterMode.
func (in *Pooler) IsURIMode() bool {
	return in.Spec.PostgresURISecret != nil && in.Spec.PostgresURISecret.Name != ""
}

// GetPostgresURISecretName returns the Secret name for the backend URI, or "" if not in URI mode.
func (in *Pooler) GetPostgresURISecretName() string {
	if in.Spec.PostgresURISecret == nil {
		return ""
	}
	return in.Spec.PostgresURISecret.Name
}

// GetPostgresURISecretKey returns the data key for the connection URI. Default: "uri".
func (in *Pooler) GetPostgresURISecretKey() string {
	if in.Spec.PostgresURISecret != nil && in.Spec.PostgresURISecret.Key != "" {
		return in.Spec.PostgresURISecret.Key
	}
	return DefaultPostgresURISecretKey
}

// GetInstanceLabelName returns the name used for app instance / cluster labels
// (Cluster name in cluster mode, pooler name in URI mode).
func (in *Pooler) GetInstanceLabelName() string {
	if in.IsClusterMode() && in.Spec.Cluster != nil {
		return in.Spec.Cluster.Name
	}
	return in.Name
}

// IsPaused returns whether all database should be paused or not.
func (in PgBouncerSpec) IsPaused() bool {
	return in.Paused != nil && *in.Paused
}

// GetAuthQuerySecretName returns the specified AuthQuerySecret name for PgBouncer
// if provided or the default name otherwise.
func (in *Pooler) GetAuthQuerySecretName() string {
	if in.Spec.PgBouncer != nil && in.Spec.PgBouncer.AuthQuerySecret != nil {
		return in.Spec.PgBouncer.AuthQuerySecret.Name
	}
	if in.IsURIMode() {
		return in.Name + DefaultPgBouncerPoolerSecretSuffix
	}
	if in.Spec.Cluster != nil && in.Spec.Cluster.Name != "" {
		return in.Spec.Cluster.Name + DefaultPgBouncerPoolerSecretSuffix
	}
	return in.Name + DefaultPgBouncerPoolerSecretSuffix
}

// GetServerTLSSecretName returns the specified server TLS secret name
// for PgBouncer if provided or the default name otherwise.
func (in *Pooler) GetServerTLSSecretName() string {
	if in.Spec.PgBouncer != nil && in.Spec.PgBouncer.ServerTLSSecret != nil {
		return in.Spec.PgBouncer.ServerTLSSecret.Name
	}

	return ""
}

// GetServerTLSSecretNameOrDefault returns the TLS secret for connecting PgBouncer
// to PostgreSQL: explicit spec or the cluster's default server cert when a Cluster exists.
func (in *Pooler) GetServerTLSSecretNameOrDefault(cluster *Cluster) string {
	if in.GetServerTLSSecretName() != "" {
		return in.GetServerTLSSecretName()
	}
	if cluster != nil {
		return cluster.GetServerTLSSecretName()
	}
	return ""
}

// GetServerCASecretNameOrDefault returns the specified server CA secret name
// for PgBouncer if provided or the default name otherwise.
func (in *Pooler) GetServerCASecretNameOrDefault(cluster *Cluster) string {
	if in.Spec.PgBouncer != nil && in.Spec.PgBouncer.ServerCASecret != nil {
		return in.Spec.PgBouncer.ServerCASecret.Name
	}
	if cluster != nil {
		return cluster.GetServerCASecretName()
	}
	return ""
}

// GetClientCASecretNameOrDefault returns the specified client CA secret name
// for PgBouncer if provided or the default name otherwise.
func (in *Pooler) GetClientCASecretNameOrDefault(cluster *Cluster) string {
	if in.Spec.PgBouncer != nil && in.Spec.PgBouncer.ClientCASecret != nil {
		return in.Spec.PgBouncer.ClientCASecret.Name
	}
	if cluster != nil {
		return cluster.GetClientCASecretName()
	}
	return ""
}

// GetClientTLSSecretNameOrDefault returns the specified client TLS secret name
// for PgBouncer if provided or the default name otherwise.
func (in *Pooler) GetClientTLSSecretNameOrDefault(cluster *Cluster) string {
	if in.Spec.PgBouncer != nil && in.Spec.PgBouncer.ClientTLSSecret != nil {
		return in.Spec.PgBouncer.ClientTLSSecret.Name
	}
	if cluster != nil {
		return cluster.GetServerTLSSecretName()
	}
	return ""
}

// GetAuthQuery returns the specified AuthQuery name for PgBouncer
// if provided or the default name otherwise.
func (in *Pooler) GetAuthQuery() string {
	if in.Spec.PgBouncer.AuthQuery != "" {
		return in.Spec.PgBouncer.AuthQuery
	}

	return DefaultPgBouncerPoolerAuthQuery
}

// IsAutomatedIntegration returns whether the Pooler integration with the
// Cluster is automated or not. URI mode (no Cluster) is never automated.
func (in *Pooler) IsAutomatedIntegration() bool {
	if in.IsURIMode() {
		return false
	}
	if in.Spec.PgBouncer == nil {
		return true
	}
	// If the user specified an AuthQuerySecret or an AuthQuery, the integration
	// is not going to be handled by the operator.
	if in.Spec.PgBouncer.AuthQuery != "" ||
		(in.Spec.PgBouncer.AuthQuerySecret != nil && in.Spec.PgBouncer.AuthQuerySecret.Name != "") ||
		(in.Spec.PgBouncer.ServerTLSSecret != nil && in.Spec.PgBouncer.ServerTLSSecret.Name != "") {
		return false
	}
	return true
}

// GetResourcesRequirements returns the resource requirements for the Pooler
func (in *Pooler) GetResourcesRequirements() corev1.ResourceRequirements {
	if in.Spec.Template == nil {
		return corev1.ResourceRequirements{}
	}

	if in.Spec.Template.Spec.Resources == nil {
		return corev1.ResourceRequirements{}
	}

	return *in.Spec.Template.Spec.Resources
}

// GetServiceAccountName returns the name of the ServiceAccount for this pooler.
func (in *Pooler) GetServiceAccountName() string {
	if in.Spec.ServiceAccountName != "" {
		return in.Spec.ServiceAccountName
	}
	return in.Name
}
