module github.com/artefactual-sdps/sfa-enduro-workflows

go 1.27.4

require (
	ariga.io/atlas v1.4.0
	ariga.io/sqlcomment v0.1.0
	chainguard.dev/go-oidctest v0.4.0
	entgo.io/ent v0.14.6
	github.com/DATA-DOG/go-sqlmock v1.5.2
	github.com/antchfx/xmlquery v1.5.2
	github.com/artefactual-labs/bagit-gython v0.7.0
	github.com/artefactual-sdps/enduro v0.36.0
	github.com/artefactual-sdps/temporal-activities v0.0.0-20261028182908-24bee595a164
	github.com/beevik/etree v1.8.1
	github.com/coreos/go-oidc/v3 v3.22.0
	github.com/deckarep/golang-set/v2 v2.9.0
	github.com/go-chi/httplog/v3 v3.5.0
	github.com/go-faster/errors v0.8.0
	github.com/go-faster/jx v1.2.0
	github.com/go-jose/go-jose/v4 v4.1.9
	github.com/go-logr/logr v1.4.4
	github.com/go-sql-driver/mysql v1.11.0
	github.com/go-viper/mapstructure/v2 v2.5.0
	github.com/golang-migrate/migrate/v4 v4.20.1
	github.com/google/go-cmp v0.7.0
	github.com/google/uuid v1.6.0
	github.com/hashicorp/go-cleanhttp v0.5.2
	github.com/jonboulle/clockwork v0.5.0
	github.com/mattn/go-sqlite3 v1.14.53
	github.com/ogen-go/ogen v1.27.0
	github.com/oklog/run v1.2.0
	github.com/richardlehane/siegfried v1.11.9
	github.com/spf13/pflag v1.1.0
	github.com/spf13/viper v1.21.0
	github.com/stretchr/testify v1.12.1
	github.com/tonglil/buflogr v1.1.1
	go.artefactual.dev/ssclient v0.11.0
	go.artefactual.dev/tools v0.28.0
	go.opentelemetry.io/otel v1.48.0
	go.opentelemetry.io/otel/metric v1.48.0
	go.opentelemetry.io/otel/trace v1.48.0
	go.temporal.io/api v1.64.5
	go.temporal.io/sdk v1.53.0
	go.uber.org/mock v0.6.0
	goa.design/goa/v3 v3.37.0
	goa.design/plugins/v3 v3.37.0
	gocloud.dev v0.50.0
	golang.org/x/oauth2 v0.38.0
	gotest.tools/v3 v3.5.2
)

require (
	cloud.google.com/go/auth v0.24.6 // indirect
	cloud.google.com/go/auth/oauth2adapt v0.3.1 // indirect
	cloud.google.com/go/compute/metadata v0.10.0 // indirect
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/azcore v1.24.1 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/azidentity v1.15.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/internal v1.13.1 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/storage/azblob v1.8.4 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/storage/internal v0.1.0 // indirect
	github.com/AzureAD/microsoft-authentication-library-for-go v1.10.1 // indirect
	github.com/STARRY-S/zip v0.2.3 // indirect
	github.com/agext/levenshtein v1.2.3 // indirect
	github.com/andybalholm/brotli v1.3.0 // indirect
	github.com/antchfx/xpath v1.3.9 // indirect
	github.com/apache/arrow-go/v18 v18.9.0 // indirect
	github.com/apparentlymart/go-textseg/v15 v15.0.0 // indirect
	github.com/apparentlymart/go-textseg/v17 v17.0.1 // indirect
	github.com/artefactual-labs/bine v0.29.0 // indirect
	github.com/aws/aws-sdk-go-v2 v1.49.1 // indirect
	github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream v1.7.30 // indirect
	github.com/aws/aws-sdk-go-v2/config v1.33.30 // indirect
	github.com/aws/aws-sdk-go-v2/credentials v1.21.11 // indirect
	github.com/aws/aws-sdk-go-v2/feature/ec2/imds v1.20.13 // indirect
	github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager v0.6.6 // indirect
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.16 // indirect
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.16 // indirect
	github.com/aws/aws-sdk-go-v2/internal/v4a v1.5.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.13.28 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/checksum v1.11.17 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.14.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/s3shared v1.20.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/s3 v1.118.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/signin v1.15.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/sso v1.40.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssooidc v1.45.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/sts v1.56.1 // indirect
	github.com/aws/smithy-go v1.29.0 // indirect
	github.com/bmatcuk/doublestar v1.3.4 // indirect
	github.com/bodgit/plumbing v1.3.0 // indirect
	github.com/bodgit/sevenzip v1.6.5 // indirect
	github.com/bodgit/windows v1.0.1 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/cli/browser v1.3.0 // indirect
	github.com/danieljoos/wincred v1.2.3 // indirect
	github.com/dimfeld/httppath v0.0.0-20170720192232-ee938bf73598 // indirect
	github.com/dlclark/regexp2/v2 v2.14.0 // indirect
	github.com/dsnet/compress v0.0.2-0.20230904184137-39efe44ab707 // indirect
	github.com/facebookgo/clock v0.0.0-20150410010913-600d898af40a // indirect
	github.com/fatih/color v1.19.0 // indirect
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/go-chi/chi/v5 v5.5.0 // indirect
	github.com/go-faster/yaml v0.4.6 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/go-logr/zapr v1.3.0 // indirect
	github.com/go-openapi/inflect v1.0.1 // indirect
	github.com/goccy/go-json v0.12.0 // indirect
	github.com/godbus/dbus/v5 v5.2.2 // indirect
	github.com/gofrs/flock v0.13.2 // indirect
	github.com/gogo/protobuf v1.3.2 // indirect
	github.com/gohugoio/hashstructure v1.1.0 // indirect
	github.com/golang-jwt/jwt/v5 v5.4.0 // indirect
	github.com/golang/groupcache v0.0.0-20241129210726-2c02b8208cf8 // indirect
	github.com/golang/mock v1.6.0 // indirect
	github.com/google/flatbuffers v25.12.19+incompatible // indirect
	github.com/google/renameio/v2 v2.0.2 // indirect
	github.com/google/s2a-go v0.1.11 // indirect
	github.com/google/safeopen v0.0.0-20260327150837-43626d6f4685 // indirect
	github.com/google/wire v0.7.0 // indirect
	github.com/googleapis/enterprise-certificate-proxy v0.3.26 // indirect
	github.com/googleapis/gax-go/v2 v2.27.1 // indirect
	github.com/gorilla/websocket v1.5.3 // indirect
	github.com/grpc-ecosystem/go-grpc-middleware/v2 v2.3.4 // indirect
	github.com/grpc-ecosystem/grpc-gateway/v2 v2.34.0 // indirect
	github.com/hashicorp/go-retryablehttp v0.7.8 // indirect
	github.com/hashicorp/golang-lru/v2 v2.0.7 // indirect
	github.com/hashicorp/hcl/v2 v2.25.0 // indirect
	github.com/klauspost/compress v1.20.5 // indirect
	github.com/klauspost/cpuid/v2 v2.4.2 // indirect
	github.com/klauspost/pgzip v1.3.0 // indirect
	github.com/kluctl/go-embed-python v0.0.0-3.15.2-20261110-1 // indirect
	github.com/kylelemons/godebug v1.1.0 // indirect
	github.com/manveru/faker v0.0.0-20171103152722-9fbc68a78c4d // indirect
	github.com/mattn/go-colorable v0.1.16 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/mholt/archives v0.1.5 // indirect
	github.com/microsoft/kiota-abstractions-go v1.12.4 // indirect
	github.com/microsoft/kiota-http-go v1.7.2 // indirect
	github.com/microsoft/kiota-serialization-form-go v1.1.9 // indirect
	github.com/microsoft/kiota-serialization-json-go v1.1.7 // indirect
	github.com/microsoft/kiota-serialization-multipart-go v1.1.7 // indirect
	github.com/microsoft/kiota-serialization-text-go v1.1.8 // indirect
	github.com/mikelolasagasti/xz v1.0.1 // indirect
	github.com/minio/minlz v1.3.2 // indirect
	github.com/mitchellh/go-wordwrap v1.0.1 // indirect
	github.com/nexus-rpc/nexus-proto-annotations v0.1.0 // indirect
	github.com/nexus-rpc/sdk-go v0.8.0 // indirect
	github.com/nwaples/rardecode/v2 v2.4.6 // indirect
	github.com/nyudlts/go-bagit v0.3.1-alpha.0.20260910131009-ba8b18a010d2 // indirect
	github.com/otiai10/copy v1.14.1 // indirect
	github.com/otiai10/mint v1.6.3 // indirect
	github.com/pelletier/go-toml/v2 v2.4.3 // indirect
	github.com/peterbourgon/ff/v4 v4.0.0-beta.1 // indirect
	github.com/pierrec/lz4/v4 v4.1.35 // indirect
	github.com/pkg/browser v0.0.0-20240102092130-5ac0b6a4141c // indirect
	github.com/richardlehane/characterize v1.0.0 // indirect
	github.com/richardlehane/match v1.0.5 // indirect
	github.com/richardlehane/mscfb v1.0.10 // indirect
	github.com/richardlehane/msoleps v1.0.6 // indirect
	github.com/richardlehane/xmldetect v1.0.2 // indirect
	github.com/robfig/cron v1.2.0 // indirect
	github.com/ross-spencer/spargo v0.4.1 // indirect
	github.com/ross-spencer/wikiprov v1.0.0 // indirect
	github.com/sagikazarmark/locafero v0.12.0 // indirect
	github.com/segmentio/asm v1.2.1 // indirect
	github.com/shopspring/decimal v1.6.0 // indirect
	github.com/sirupsen/logrus v1.10.2 // indirect
	github.com/sorairolake/lzip-go v0.3.8 // indirect
	github.com/spf13/afero v1.16.1 // indirect
	github.com/spf13/cast v1.10.0 // indirect
	github.com/stangelandcl/ppmd v0.1.1 // indirect
	github.com/std-uritemplate/std-uritemplate/go/v2 v2.1.0 // indirect
	github.com/stretchr/objx v0.8.0 // indirect
	github.com/subosito/gotenv v1.6.0 // indirect
	github.com/tailscale/hujson v0.0.0-20260727124030-b80ff77dac4f // indirect
	github.com/ulikunitz/xz v0.5.18 // indirect
	github.com/zalando/go-keyring v0.2.8 // indirect
	github.com/zclconf/go-cty v1.20.0 // indirect
	github.com/zclconf/go-cty-yaml v1.2.0 // indirect
	github.com/zeebo/xxh3 v1.2.0 // indirect
	go.mongodb.org/mongo-driver v1.17.10 // indirect
	go.opencensus.io v0.24.0 // indirect
	go.opentelemetry.io/auto/sdk v1.2.2 // indirect
	go.opentelemetry.io/otel/log v1.48.0 // indirect
	go.opentelemetry.io/otel/sdk v1.48.0 // indirect
	go.opentelemetry.io/otel/sdk/metric v1.48.0 // indirect
	go.uber.org/multierr v1.11.0 // indirect
	go.uber.org/zap v1.28.0 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	go4.org v0.0.0-20261028031214-ed6929a230fe // indirect
	golang.org/x/crypto v0.61.0 // indirect
	golang.org/x/exp v0.0.0-20261210151726-b1bff2ab1152 // indirect
	golang.org/x/image v0.49.0 // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/term v0.49.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/time v0.16.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
	golang.org/x/xerrors v0.0.0-20240903120638-7835f813f4da // indirect
	google.golang.org/api v0.317.0 // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20261208174415-ec42e8b014cb // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261208174415-ec42e8b014cb // indirect
	google.golang.org/grpc v1.85.1 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

tool github.com/artefactual-labs/bine
