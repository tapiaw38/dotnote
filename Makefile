.PHONY: test cover gen-mocks check-arch check-windows check-mobile mobile-android mobile-android-emulator

test:
	go test ./...

cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

gen-mocks:
	go generate ./...

check-arch:
	node scripts/check-arch.mjs
	node scripts/check-comments.mjs
	node scripts/check-file-size.mjs
	go run ./scripts/commentscan -strict
	go vet ./...
	go test ./internal/platform/archtest/...

check-windows:
	GOOS=windows CGO_ENABLED=0 go vet ./...

check-mobile:
	GOOS=android go list -deps ./mobile >/dev/null
	CGO_ENABLED=0 GOOS=android GOARCH=arm64 go vet ./mobile/...
	go test ./internal/platform/archtest -run TestMobileAndroidDependenciesStayPortable

mobile-android:
	mkdir -p mobile/build
	ANDROID_HOME=$${ANDROID_HOME:-$(HOME)/Android/Sdk} ANDROID_NDK_HOME=$${ANDROID_NDK_HOME:-$${ANDROID_HOME:-$(HOME)/Android/Sdk}/ndk/28.2.13676358} JAVA_HOME=$${JAVA_HOME:-/usr/lib/jvm/java-21-openjdk} PATH="$(HOME)/go/bin:$$PATH" gomobile bind -target=android/arm64 -androidapi 24 -javapkg com.dotnote.core.go -trimpath -ldflags "-s -w" -o mobile/build/dotnote-core.aar ./mobile

mobile-android-emulator:
	node scripts/mobile-emulator.mjs
