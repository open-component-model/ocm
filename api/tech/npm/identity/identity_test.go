package identity_test

import (
	. "github.com/mandelsoft/goutils/testutils"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "ocm.software/ocm/api/tech/npm/identity"

	"ocm.software/ocm/api/credentials"
	"ocm.software/ocm/api/credentials/identity/hostpath"
	common "ocm.software/ocm/api/utils/misc"
)

var _ = Describe("consumer id handling", func() {
	const (
		host  = "npm.registry.acme.com"
		teamA = "https://" + host + "/api/npm/team-a"
		teamB = "https://" + host + "/api/npm/team-b"
	)

	DescribeTable("id determination",
		func(rawURL, groupId, pathprefix string) {
			id := Must(GetConsumerId(rawURL, groupId))
			Expect(id.Type()).To(Equal(CONSUMER_TYPE))
			Expect(id[hostpath.ID_HOSTNAME]).To(Equal(host))
			Expect(id[hostpath.ID_PATHPREFIX]).To(Equal(pathprefix))
		},
		Entry("registry only", teamA, "", "api/npm/team-a"),
		Entry("registry with trailing slash", teamA+"/", "", "api/npm/team-a"),
		Entry("package", teamA, "pkg", "api/npm/team-a/pkg"),
		Entry("package below registry with trailing slash", teamA+"/", "pkg", "api/npm/team-a/pkg"),
		Entry("scoped package", teamA, "@scope/pkg", "api/npm/team-a/@scope/pkg"),
		Entry("package below registry without path", "https://"+host, "@scope/pkg", "@scope/pkg"),
		Entry("current directory", teamA, ".", "api/npm/team-a"),
		Entry("parent directory", teamA, "..", "api/npm/team-a"),
		Entry("sibling path", teamA, "../team-b/pkg", "api/npm/team-a/team-b/pkg"),
		Entry("sibling path behind a scope", teamA, "@scope/../../team-b/pkg", "api/npm/team-a/team-b/pkg"),
		Entry("above the host root", teamA, "../../../..", "api/npm/team-a"),
		Entry("encoded dot segments", teamA, "%2e%2e/team-b", "api/npm/team-a/%2e%2e/team-b"),
		Entry("encoded dot segments and slash", teamA, "%2e%2e%2fteam-b", "api/npm/team-a/%2e%2e%2fteam-b"),
	)

	Context("query credentials", func() {
		var ctx credentials.Context

		propsA := common.Properties{ATTR_TOKEN: "team-a"}
		propsB := common.Properties{ATTR_TOKEN: "team-b"}

		BeforeEach(func() {
			ctx = credentials.New()
			ctx.SetCredentialsForConsumer(Must(GetConsumerId(teamA, "")), credentials.NewCredentials(propsA))
			ctx.SetCredentialsForConsumer(Must(GetConsumerId(teamB, "")), credentials.NewCredentials(propsB))
		})

		DescribeTable("selects the credentials of the registry",
			func(registry, pkg string, props common.Properties) {
				creds := Must(GetCredentials(ctx, registry, pkg))
				Expect(creds).NotTo(BeNil())
				Expect(creds.Properties()).To(Equal(props))
			},
			Entry("package", teamA, "pkg", propsA),
			Entry("scoped package", teamA, "@scope/pkg", propsA),
			Entry("package of the other registry", teamB, "pkg", propsB),
			Entry("parent directory", teamA, "..", propsA),
			Entry("sibling path", teamA, "../team-b/pkg", propsA),
			Entry("sibling path behind a scope", teamA, "@scope/../../team-b/pkg", propsA),
			Entry("encoded dot segments", teamA, "%2e%2e/team-b/pkg", propsA),
			Entry("encoded dot segments and slash", teamA, "%2e%2e%2fteam-b%2fpkg", propsA),
		)
	})
})
