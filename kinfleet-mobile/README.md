# Kinfleet Mobile

Flutter app for Kinfleet (Android and iOS).

## Run

```bash
flutter pub get
flutter run
```

## Check

```bash
flutter analyze
flutter test
```

The app talks to the Go backend in `../backend`. On an Android emulator, `localhost` is the emulator itself, so use `http://10.0.2.2:8080` to reach a backend running on your computer.
