/* Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 *
 * Copyright the KubeVirt Authors.
 *
 */

package arch

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	v1 "kubevirt.io/api/core/v1"

	"kubevirt.io/kubevirt/pkg/libvmi"
	"kubevirt.io/kubevirt/pkg/virt-launcher/virtwrap/api"
)

var _ = Describe("Arch Converter", func() {
	DescribeTable("Should create a new archConverter for the correct architecture", func(arch string, result Converter) {
		ac := NewConverter(arch)

		Expect(ac).To(Equal(result))
	},
		Entry("amd64", "amd64", converterAMD64{}),
		Entry("arm64", "arm64", converterARM64{}),
		Entry("s390x", "s390x", converterS390X{}),
		Entry("ppc64le", "ppc64le", converterPPC64{}),
		Entry("unknown", "unknown", converterAMD64{}),
	)

	DescribeTable("Configurator", func(arch string, expectLargeDecrementerOff bool) {
		domain := &api.Domain{}
		Expect(NewConverter(arch).Configurator().Configure(libvmi.New(), domain)).To(Succeed())

		if expectLargeDecrementerOff {
			Expect(domain.Spec.QEMUCmd).ToNot(BeNil())
			Expect(domain.Spec.QEMUCmd.QEMUArg).To(ContainElements(api.Arg{Value: "-machine"}, api.Arg{Value: "cap-large-decr=off"}))
		} else {
			Expect(domain).To(Equal(&api.Domain{}))
		}
	},
		Entry("should not change the domain on amd64", "amd64", false),
		Entry("should not change the domain on arm64", "arm64", false),
		Entry("should not change the domain on s390x", "s390x", false),
		Entry("should disable the large decrementer on ppc64le", "ppc64le", true),
	)

	Context("IsUSBNeeded on AMD64", func() {
		It("should require a USB controller on amd64 when an input device has an empty bus", func() {
			vmi := libvmi.New()
			vmi.Spec.Domain.Devices.Inputs = []v1.Input{{}}
			ac := NewConverter("amd64")
			Expect(ac.IsUSBNeeded(vmi)).To(BeTrue())
		})
	})
})
