/*___INFO__MARK_BEGIN__*/
/*************************************************************************
*  Copyright 2026 HPC-Gridware GmbH
*
*  Licensed under the Apache License, Version 2.0 (the "License");
*  you may not use this file except in compliance with the License.
*  You may obtain a copy of the License at
*
*      http://www.apache.org/licenses/LICENSE-2.0
*
*  Unless required by applicable law or agreed to in writing, software
*  distributed under the License is distributed on an "AS IS" BASIS,
*  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
*  See the License for the specific language governing permissions and
*  limitations under the License.
*
************************************************************************/
/*___INFO__MARK_END__*/

// Integration specs for host configurations against a live cluster. They
// change one host configuration and write the original back afterwards;
// they skip without a reachable cluster (see clusterAvailable).

package core_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/hpc-gridware/go-clusterscheduler/pkg/qconf/core"
)

var _ = Describe("Host configurations on a live cluster", Label("integration"), func() {
	var (
		qc   *core.CommandLineQConf
		host string
	)

	BeforeEach(func() {
		skipIfNoCluster()
		qc = newClusterQConf()
		names, err := qc.ShowHostConfigurations()
		Expect(err).NotTo(HaveOccurred())
		Expect(names).NotTo(BeEmpty(), "an installed cluster has the master's host configuration")
		host = names[0]
		original, err := qc.ShowHostConfiguration(host)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() {
			Expect(qc.ModifyHostConfiguration(host, original)).To(Succeed())
		})
	})

	It("stores a list field as one line that holds every element", func() {
		cfg, err := qc.ShowHostConfiguration(host)
		Expect(err).NotTo(HaveOccurred())
		cfg.ExecdParams = []string{"KEEP_ACTIVE=TRUE", "S_DESCRIPTORS=4096"}
		cfg.GidRange = []string{"20000-20100", "30000-30100"}
		Expect(qc.ModifyHostConfiguration(host, cfg)).To(Succeed())

		out, err := exec.Command("qconf", "-sconf", host).CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), string(out))
		var execdParams, gidRange []string
		for _, line := range strings.Split(string(out), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}
			switch fields[0] {
			case "execd_params":
				execdParams = append(execdParams, fields[1])
			case "gid_range":
				gidRange = append(gidRange, fields[1])
			}
		}
		Expect(execdParams).To(Equal([]string{"KEEP_ACTIVE=TRUE,S_DESCRIPTORS=4096"}), string(out))
		Expect(gidRange).To(Equal([]string{"20000-20100,30000-30100"}), string(out))
	})

	It("reads every host configuration in one batch, the same structs as single reads", func() {
		cfg, err := qc.ShowHostConfiguration(host)
		Expect(err).NotTo(HaveOccurred())
		cfg.ExecdParams = []string{"KEEP_ACTIVE=TRUE"}
		Expect(qc.ModifyHostConfiguration(host, cfg)).To(Succeed())

		names, err := qc.ShowHostConfigurations()
		Expect(err).NotTo(HaveOccurred())
		cfgs, err := qc.ShowAllHostConfigurationsContext(context.Background(), nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(cfgs).To(HaveLen(len(names)))
		for i, got := range cfgs {
			Expect(got.Name).To(Equal(names[i]))
			one, err := qc.ShowHostConfiguration(got.Name)
			Expect(err).NotTo(HaveOccurred())
			Expect(got).To(Equal(one), "batched and single read of "+got.Name)
		}
	})

	It("leaves out a host without configuration and one that does not resolve", func() {
		real, err := exec.LookPath("qconf")
		Expect(err).NotTo(HaveOccurred())
		// The wrapper lists two extra hosts, the way a host deleted or
		// renamed between "-sconfl" and "-sconf" looks to the batched read.
		wrapper := filepath.Join(GinkgoT().TempDir(), "qconf-extra-hosts")
		Expect(os.WriteFile(wrapper, []byte(`#!/bin/sh
if [ "$1" = "-sconfl" ]; then "`+real+`" -sconfl || exit $?; echo localhost; echo gone1; exit 0; fi
exec "`+real+`" "$@"
`), 0o755)).To(Succeed())
		wrapped, err := core.NewCommandLineQConf(core.CommandLineQConfConfig{Executable: wrapper})
		Expect(err).NotTo(HaveOccurred())

		names, err := qc.ShowHostConfigurations()
		Expect(err).NotTo(HaveOccurred())
		cfgs, err := wrapped.ShowAllHostConfigurationsContext(context.Background(), nil)
		Expect(err).NotTo(HaveOccurred())
		var got []string
		for _, cfg := range cfgs {
			got = append(got, cfg.Name)
		}
		Expect(got).To(Equal(names))
	})
})
