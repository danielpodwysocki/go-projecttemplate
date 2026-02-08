# cmd

This directory contains a subdirectory for each program this repository builds.

Each subdirectory should have its own `main.go` and represents a separate:
- CLI tool
- Microservice
- Async worker (eg. rabbit consumer)
- Or any other deployable artifact

Exception: JavaScript frontend code goes in `frontends/` instead.

