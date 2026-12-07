# Codemowers COSI v1alpha1 controller

Branch `codemowers/release-0.2` starts at upstream
`af7caee676248471a1c5cf2028cee4500f6e64c6`.

It preserves the BucketClaim identity across failed status/finalizer updates,
preserves concurrent readiness, and records Events in each object's namespace.
Regression tests inject repeated API conflicts for both update paths.

Run the controller and shared-runtime tests:

```sh
go test ./controller/...
go test -C internal ./runtime
```

Build from the repository root:

```sh
COSI_REVISION=$(git rev-parse HEAD)
docker build -f controller/Dockerfile \
  --build-arg SOURCE_REVISION="$COSI_REVISION" \
  -t "ghcr.io/codemowers/cosi-controller:sha-$COSI_REVISION" .
```

The controller-image workflow runs the tests and publishes the commit-tagged
image to GHCR. Deployments should pin the resulting image digest. The image
records this repository and source commit in OCI labels. This branch retains
COSI v1alpha1; it is not a migration to the v1alpha2 API.
