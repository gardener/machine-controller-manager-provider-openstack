// SPDX-FileCopyrightText: Contributors to the Gardener project
//
// SPDX-License-Identifier: Apache-2.0

package validation

import (
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gstruct"
	"github.com/onsi/gomega/types"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/utils/ptr"

	. "github.com/gardener/machine-controller-manager-provider-openstack/pkg/apis/cloudprovider"
	api "github.com/gardener/machine-controller-manager-provider-openstack/pkg/apis/openstack"
)

var _ = Describe("Validation", func() {
	Describe("#MachineProviderConfig", func() {
		var (
			machineProviderConfig *api.MachineProviderConfig
		)

		BeforeEach(func() {
			machineProviderConfig = &api.MachineProviderConfig{
				Spec: api.MachineProviderConfigSpec{
					ImageID:          "550e8400-e29b-41d4-a716-446655440000",
					ImageName:        "imageName",
					Region:           "region",
					AvailabilityZone: "zone",
					FlavorName:       "flavor",
					KeyName:          "key",
					SecurityGroups:   nil,
					Tags: map[string]string{
						fmt.Sprintf("%s-foo", ServerTagRolePrefix):    "1",
						fmt.Sprintf("%s-foo", ServerTagClusterPrefix): "1",
					},
					NetworkID:       "networkID",
					SubnetID:        nil,
					PodNetworkCIDRs: []string{"10.0.0.1/8"},
					RootDiskSize:    0,
					UseConfigDrive:  nil,
					ServerGroupID:   nil,
					Networks:        nil,
				},
			}
		})

		Context("rootDiskAvailabilityZone", func() {
			It("should fail if set without rootDiskType", func() {
				machineProviderConfig.Spec.RootDiskAvailabilityZone = ptr.To("nova")
				err := validateMachineProviderConfig(machineProviderConfig).ToAggregate()
				Expect(err).To(HaveOccurred())
			})

			It("should succeed if set together with rootDiskType", func() {
				machineProviderConfig.Spec.RootDiskAvailabilityZone = ptr.To("nova")
				machineProviderConfig.Spec.RootDiskType = ptr.To("fast")
				err := validateMachineProviderConfig(machineProviderConfig).ToAggregate()
				Expect(err).ToNot(HaveOccurred())
			})
		})

		Context("required fields", func() {
			It("should return no error", func() {
				err := validateMachineProviderConfig(machineProviderConfig).ToAggregate()
				Expect(err).ToNot(HaveOccurred())
			})

			It("should return error if required fields are missing", func() {
				spec := &machineProviderConfig.Spec
				spec.Region = ""
				spec.FlavorName = ""
				spec.AvailabilityZone = ""
				spec.PodNetworkCIDRs = nil
				err := validateMachineProviderConfig(machineProviderConfig)

				Expect(err).To(ConsistOf(
					PointTo(MatchFields(IgnoreExtras, Fields{
						"Type":  BeEquivalentTo("FieldValueRequired"),
						"Field": Equal("spec.region"),
					})),
					PointTo(MatchFields(IgnoreExtras, Fields{
						"Type":  BeEquivalentTo("FieldValueRequired"),
						"Field": Equal("spec.flavorName"),
					})),
					PointTo(MatchFields(IgnoreExtras, Fields{
						"Type":  BeEquivalentTo("FieldValueRequired"),
						"Field": Equal("spec.availabilityZone"),
					})),
					PointTo(MatchFields(IgnoreExtras, Fields{
						"Type":  BeEquivalentTo("FieldValueRequired"),
						"Field": Equal("spec.PodNetworkCIDRs"),
					})),
				))
			})
		})

		Context("#Networks", func() {
			It("should not allow Networks and NetworkID data in the same request", func() {
				spec := &machineProviderConfig.Spec
				spec.Networks = []api.OpenStackNetwork{
					{
						Id:         "foo",
						Name:       "",
						PodNetwork: false,
					},
				}

				err := validateMachineProviderConfig(machineProviderConfig)
				Expect(err).To(ConsistOf(
					PointTo(MatchFields(IgnoreExtras, Fields{
						"Type":  BeEquivalentTo("FieldValueForbidden"),
						"Field": Equal("spec.networks"),
					})),
				))
			})

			It("should not allow missing Networks and NetworkID in the same request", func() {
				spec := &machineProviderConfig.Spec
				spec.NetworkID = ""

				err := validateMachineProviderConfig(machineProviderConfig)
				Expect(err).To(ConsistOf(
					PointTo(MatchFields(IgnoreExtras, Fields{
						"Type":  BeEquivalentTo("FieldValueForbidden"),
						"Field": Equal("spec.networkID"),
					})),
				))
			})

			It("should fail if Networks member are incorrect", func() {
				spec := &machineProviderConfig.Spec
				spec.NetworkID = ""
				spec.Networks = []api.OpenStackNetwork{
					{
						Id:         "foo",
						Name:       "foo",
						PodNetwork: false,
					},
				}
				err := validateMachineProviderConfig(machineProviderConfig)
				Expect(err).To(ConsistOf(
					PointTo(MatchFields(IgnoreExtras, Fields{
						"Type":  BeEquivalentTo("FieldValueForbidden"),
						"Field": Equal("spec.networks[0]"),
					})),
				))
			})
		})

		Context("#Tags", func() {
			It("should return an error if the cluster tags are missing", func() {
				spec := &machineProviderConfig.Spec
				spec.Tags = map[string]string{}

				err := validateMachineProviderConfig(machineProviderConfig)
				Expect(err).To(ConsistOf(
					PointTo(MatchFields(IgnoreExtras, Fields{
						"Type":  BeEquivalentTo("FieldValueRequired"),
						"Field": Equal("spec.tags"),
					})),
					PointTo(MatchFields(IgnoreExtras, Fields{
						"Type":  BeEquivalentTo("FieldValueRequired"),
						"Field": Equal("spec.tags"),
					})),
				))
			})
		})

		Context("#Charset and UUID validation", func() {
			It("should fail if imageName contains control characters", func() {
				machineProviderConfig.Spec.ImageID = ""
				machineProviderConfig.Spec.ImageName = "image\nname"
				err := validateMachineProviderConfig(machineProviderConfig)
				Expect(err).To(ContainElement(invalidFieldErr("spec.imageName")))
			})

			It("should fail if imageID is not a valid UUID", func() {
				machineProviderConfig.Spec.ImageID = "not-a-uuid"
				err := validateMachineProviderConfig(machineProviderConfig)
				Expect(err).To(ContainElement(invalidFieldErr("spec.imageID")))
			})

			It("should pass if imageID is a valid UUID", func() {
				machineProviderConfig.Spec.ImageID = "550e8400-e29b-41d4-a716-446655440000"
				machineProviderConfig.Spec.ImageName = ""
				err := validateMachineProviderConfig(machineProviderConfig).ToAggregate()
				Expect(err).ToNot(HaveOccurred())
			})

			It("should fail if flavorName contains control characters", func() {
				machineProviderConfig.Spec.FlavorName = "flavor\x00name"
				err := validateMachineProviderConfig(machineProviderConfig)
				Expect(err).To(ContainElement(invalidFieldErr("spec.flavorName")))
			})

			It("should fail if rootDiskType contains control characters", func() {
				machineProviderConfig.Spec.RootDiskType = ptr.To("type\nwith\nnewlines")
				err := validateMachineProviderConfig(machineProviderConfig)
				Expect(err).To(ContainElement(invalidFieldErr("spec.rootDiskType")))
			})

			It("should pass if rootDiskType contains only printable characters", func() {
				machineProviderConfig.Spec.RootDiskType = ptr.To("fast-ssd 01")
				err := validateMachineProviderConfig(machineProviderConfig).ToAggregate()
				Expect(err).ToNot(HaveOccurred())
			})

			It("should fail if rootDiskAvailabilityZone contains control characters", func() {
				machineProviderConfig.Spec.RootDiskType = ptr.To("fast")
				machineProviderConfig.Spec.RootDiskAvailabilityZone = ptr.To("nova\nzone")
				err := validateMachineProviderConfig(machineProviderConfig)
				Expect(err).To(ContainElement(invalidFieldErr("spec.rootDiskAvailabilityZone")))
			})

			It("should pass if rootDiskAvailabilityZone contains only printable characters", func() {
				machineProviderConfig.Spec.RootDiskType = ptr.To("fast")
				machineProviderConfig.Spec.RootDiskAvailabilityZone = ptr.To("nova-zone-1")
				err := validateMachineProviderConfig(machineProviderConfig).ToAggregate()
				Expect(err).ToNot(HaveOccurred())
			})

			It("should fail if serverGroupID is not a valid UUID", func() {
				machineProviderConfig.Spec.ServerGroupID = ptr.To("not-a-uuid")
				err := validateMachineProviderConfig(machineProviderConfig)
				Expect(err).To(ContainElement(invalidFieldErr("spec.serverGroupID")))
			})

			It("should pass if serverGroupID is a valid UUID", func() {
				machineProviderConfig.Spec.ServerGroupID = ptr.To("550e8400-e29b-41d4-a716-446655440000")
				err := validateMachineProviderConfig(machineProviderConfig).ToAggregate()
				Expect(err).ToNot(HaveOccurred())
			})

			It("should fail if a securityGroup contains control characters", func() {
				machineProviderConfig.Spec.SecurityGroups = []string{"default", "bad\ngroup"}
				err := validateMachineProviderConfig(machineProviderConfig)
				Expect(err).To(ContainElement(invalidFieldErr("spec.securityGroups[1]")))
			})

			It("should pass if securityGroups contain only printable characters", func() {
				machineProviderConfig.Spec.SecurityGroups = []string{"default", "my-sg 01"}
				err := validateMachineProviderConfig(machineProviderConfig).ToAggregate()
				Expect(err).ToNot(HaveOccurred())
			})

			It("should fail if subnetID is not a valid UUID", func() {
				machineProviderConfig.Spec.SubnetID = ptr.To("not-a-uuid")
				err := validateMachineProviderConfig(machineProviderConfig)
				Expect(err).To(ContainElement(invalidFieldErr("spec.subnetID")))
			})

			It("should pass if subnetID is a valid UUID", func() {
				machineProviderConfig.Spec.SubnetID = ptr.To("550e8400-e29b-41d4-a716-446655440000")
				err := validateMachineProviderConfig(machineProviderConfig).ToAggregate()
				Expect(err).ToNot(HaveOccurred())
			})

			It("should fail if an entry in subnetIDs is not a valid UUID", func() {
				machineProviderConfig.Spec.SubnetIDs = []string{"550e8400-e29b-41d4-a716-446655440000", "not-a-uuid"}
				err := validateMachineProviderConfig(machineProviderConfig)
				Expect(err).To(ContainElement(invalidFieldErr("spec.subnetIDs[1]")))
			})

			It("should pass if all subnetIDs are valid UUIDs", func() {
				machineProviderConfig.Spec.SubnetIDs = []string{"550e8400-e29b-41d4-a716-446655440000", "6ba7b810-9dad-11d1-80b4-00c04fd430c8"}
				err := validateMachineProviderConfig(machineProviderConfig).ToAggregate()
				Expect(err).ToNot(HaveOccurred())
			})
		})

		Context("#Tags multiplicity", func() {
			It("should fail if two cluster-prefix tag keys are present", func() {
				spec := &machineProviderConfig.Spec
				spec.Tags = map[string]string{
					fmt.Sprintf("%s-foo", ServerTagClusterPrefix): "1",
					fmt.Sprintf("%s-bar", ServerTagClusterPrefix): "2",
					fmt.Sprintf("%s-foo", ServerTagRolePrefix):    "1",
				}
				err := validateMachineProviderConfig(machineProviderConfig)
				Expect(err).To(ContainElement(invalidFieldErr("spec.tags")))
			})

			It("should fail if two role-prefix tag keys are present", func() {
				spec := &machineProviderConfig.Spec
				spec.Tags = map[string]string{
					fmt.Sprintf("%s-foo", ServerTagClusterPrefix): "1",
					fmt.Sprintf("%s-foo", ServerTagRolePrefix):    "1",
					fmt.Sprintf("%s-bar", ServerTagRolePrefix):    "2",
				}
				err := validateMachineProviderConfig(machineProviderConfig)
				Expect(err).To(ContainElement(invalidFieldErr("spec.tags")))
			})

			It("should not match a key that only contains the prefix but does not start with it", func() {
				spec := &machineProviderConfig.Spec
				spec.Tags = map[string]string{
					fmt.Sprintf("%s-foo", ServerTagClusterPrefix):       "1",
					fmt.Sprintf("%s-foo", ServerTagRolePrefix):          "1",
					fmt.Sprintf("extra-%s-foo", ServerTagClusterPrefix): "2",
				}
				err := validateMachineProviderConfig(machineProviderConfig).ToAggregate()
				Expect(err).ToNot(HaveOccurred())
			})

			It("should fail if a tag key contains control characters", func() {
				spec := &machineProviderConfig.Spec
				spec.Tags = map[string]string{
					fmt.Sprintf("%s-foo", ServerTagClusterPrefix): "1",
					fmt.Sprintf("%s-foo", ServerTagRolePrefix):    "1",
					"bad\x00key": "value",
				}
				err := validateMachineProviderConfig(machineProviderConfig)
				Expect(err).To(ContainElement(invalidFieldErr("spec.tags")))
			})
		})
		Context("#KeyName", func() {
			It("should accept an empty value", func() {
				spec := &machineProviderConfig.Spec
				spec.KeyName = ""

				err := validateMachineProviderConfig(machineProviderConfig)
				Expect(err).To(BeEmpty())
			})
		})
	})

	Describe("#Secret", func() {

		var secret *corev1.Secret

		BeforeEach(func() {
			secret = &corev1.Secret{
				Data: map[string][]byte{
					OpenStackAuthURL:    []byte("auth"),
					OpenStackUsername:   []byte("user"),
					OpenStackPassword:   []byte("pwd"),
					OpenStackDomainName: []byte("domain"),
					OpenStackTenantName: []byte("tenant"),
				},
			}
		})

		It("should not fail", func() {
			err := validateSecret(secret).ToAggregate()
			Expect(err).ToNot(HaveOccurred())
		})

		It("should fail if required fields are missing", func() {
			secret = &corev1.Secret{}

			err := validateSecret(secret)
			Expect(err).To(ConsistOf(
				PointTo(MatchFields(IgnoreExtras, Fields{
					"Type":  BeEquivalentTo("FieldValueRequired"),
					"Field": Equal("data[authURL]"),
				})),
				PointTo(MatchFields(IgnoreExtras, Fields{
					"Type":  BeEquivalentTo("FieldValueRequired"),
					"Field": Equal("data[username]"),
				})),
				PointTo(MatchFields(IgnoreExtras, Fields{
					"Type":  BeEquivalentTo("FieldValueRequired"),
					"Field": Equal("data[password]"),
				})),
				PointTo(MatchFields(IgnoreExtras, Fields{
					"Type":  BeEquivalentTo("FieldValueRequired"),
					"Field": Equal("data[domainName]"),
				})),
				PointTo(MatchFields(IgnoreExtras, Fields{
					"Type":  BeEquivalentTo("FieldValueRequired"),
					"Field": Equal("data[tenantName]"),
				})),
				PointTo(MatchFields(IgnoreExtras, Fields{
					"Type":  BeEquivalentTo("FieldValueRequired"),
					"Field": Equal("data[applicationCredentialID]"),
				})),
				PointTo(MatchFields(IgnoreExtras, Fields{
					"Type":  BeEquivalentTo("FieldValueRequired"),
					"Field": Equal("data[applicationCredentialName]"),
				})),
				PointTo(MatchFields(IgnoreExtras, Fields{
					"Type":  BeEquivalentTo("FieldValueRequired"),
					"Field": Equal("data[applicationCredentialSecret]"),
				})),
			))
		})

		It("should fail if application credential id or name field are missing", func() {
			delete(secret.Data, OpenStackPassword)
			secret.Data[OpenStackApplicationCredentialSecret] = []byte("app-secret")

			err := validateSecret(secret)
			Expect(err).To(ConsistOf(
				PointTo(MatchFields(IgnoreExtras, Fields{
					"Type":  BeEquivalentTo("FieldValueRequired"),
					"Field": Equal("data[" + OpenStackApplicationCredentialID + "]"),
				})),
				PointTo(MatchFields(IgnoreExtras, Fields{
					"Type":  BeEquivalentTo("FieldValueRequired"),
					"Field": Equal("data[" + OpenStackApplicationCredentialName + "]"),
				})),
			))
		})

		It("should succeed if application credentials are used (id + secret)", func() {
			delete(secret.Data, OpenStackUsername)
			delete(secret.Data, OpenStackPassword)
			secret.Data[OpenStackApplicationCredentialID] = []byte("app-id")
			secret.Data[OpenStackApplicationCredentialSecret] = []byte("app-secret")

			err := validateSecret(secret).ToAggregate()
			Expect(err).ToNot(HaveOccurred())
		})

		It("should succeed if application credentials are used (id + name + secret)", func() {
			delete(secret.Data, OpenStackUsername)
			delete(secret.Data, OpenStackPassword)
			secret.Data[OpenStackApplicationCredentialID] = []byte("app-id")
			secret.Data[OpenStackApplicationCredentialName] = []byte("app-name")
			secret.Data[OpenStackApplicationCredentialSecret] = []byte("app-secret")

			err := validateSecret(secret).ToAggregate()
			Expect(err).ToNot(HaveOccurred())
		})

		It("should succeed if application credentials are used (username + name + secret)", func() {
			delete(secret.Data, OpenStackPassword)
			secret.Data[OpenStackApplicationCredentialName] = []byte("app-name")
			secret.Data[OpenStackApplicationCredentialSecret] = []byte("app-secret")

			err := validateSecret(secret).ToAggregate()
			Expect(err).ToNot(HaveOccurred())
		})

		It("should fail if Insecure has erroneous value", func() {
			secret.Data[OpenStackInsecure] = []byte("foo")

			err := validateSecret(secret).ToAggregate()
			Expect(err).To(HaveOccurred())
		})
	})

	Describe("#UserData", func() {
		var secret *corev1.Secret

		BeforeEach(func() {
			secret = &corev1.Secret{
				Data: map[string][]byte{
					UserData: []byte("foo"),
				},
			}
		})

		It("should fail if no user data found", func() {
			// empty secret
			secret = &corev1.Secret{}

			err := validateUserData(secret).ToAggregate()
			Expect(err).To(HaveOccurred())
		})

		It("should pass if user data found", func() {
			err := validateUserData(secret).ToAggregate()
			Expect(err).ToNot(HaveOccurred())
		})
	})
})

// invalidFieldErr returns a matcher that checks a *field.Error has FieldValueInvalid type for the given field path.
func invalidFieldErr(fieldPath string) types.GomegaMatcher {
	return PointTo(MatchFields(IgnoreExtras, Fields{
		"Type":  BeEquivalentTo("FieldValueInvalid"),
		"Field": Equal(fieldPath),
	}))
}
