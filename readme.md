# huaweicloud-sdk-go-v3 Fork

This fork is made for lego of [huaweicloud-sdk-go-v3](https://github.com/huaweicloud/huaweicloud-sdk-go-v3), and contains only the code related to [`service/dns/v2`](https://github.com/huaweicloud/huaweicloud-sdk-go-v3/tree/master/services/dns/v2).

The goal is to update the `go.mongodb.org/mongo-driver` dependency to the v2 (`go.mongodb.org/mongo-driver/v2`).

**This fork is not intended for use outside of lego, and it can be deleted/archived at any time.**

The code of the module is inside the branch [`servicednsv2`](https://github.com/go-acme/huaweicloudv3dns/tree/servicednsv2).

### Maintenance

The script to update the fork is `update.sh`.

The env var `LIB_VERSION` can be updated to reference a specific targeted version.

I update the branch "manually" by calling the script regularly.

Only version containing changes related to `services/dns/v2` are created:
if there is no changes related to this inside the upstream repo, the version is not created on the fork.
