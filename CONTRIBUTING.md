# Working with this repo

# Architecture

This repository intentionally splits business and data fetching logic.

Pure business logic lives in `internal/services`. I expect 100% test coverage here no matter what.
Pure data fetching logic lives in `internal/repositories`. This can mostly be tested during e2e tests, but rarely during unit tests.

A repository is an interface, eg. UserRepository can have GetUsers and AddUser

Its implementation must than conform to the same interface - eg. PostGresUserRepository in `internal/repositories/userrepository/postgres.go` must implement UserRepository.
For tests, MockUserRepository would be provided. Thanks to Go's explicit error types, we can simulate different failure modes - eg. http timeouts and see how the business layer handles them.

`internal/platform` can contain some more generic ingredients, such as database connectors, auth layers, etc. 

For a more verbose writeup, see [AGENTS.md](AGENTS.md)



# Development workflow - high level/what do you get

On a high-level, the dev tooling has the following features:
- when you open the project, you will get all necessary packages installed with the correct version.
- when you open another project using this template, the right dependencies will again load.
  That means you can use different Go versions (same goes for any other package/tooling) and each project will automatically target the correct one.
- all CI is reproducible locally via a single command
- baseline guidance to respect project conventions and architecture is provided for your LLM in AGENTS.md

After following the instructions in the [Tooling](tooling) section, you will be able to start a dev env with:

```
task dev
```

## How CI should look

Each CI action must be defined as a Taskfile target.
All dependencies must be contained within `flake.nix`. The only remaining action for the CI is to consume it via `nix develop -c task <target name>`

This ensures developers, CI and LLMs all receive the same tooling and environment.
Actions you expect your LLM to take are recommended to be put in `AGENTS.md`

Any larger logic should be extracted to hack/

Any scripting languages contained within should be linted via the `lint-tooling` target.

## Prerequisites - Tooling

To get up&running, you will need:

- some container engine. docker&podman should work. YMMV with others.
- nix-shell installed and configured to allow flakes and command execution.
  To set it up on macOS, check upstream docs.

    TLDR; for Linux-based systems:
    1) install this via the multi-user installation: https://nixos.org/download/
    2) put this in your /etc/nix/nix.conf:
    ```
    extra-experimental-features = nix-command flakes
    ```
    3) systemctl daemon-reload && systemctl restart nix
- optional: direnv installed https://direnv.net/

## Using the dev environment

Assuming you end up using direnv, once you set up your project you will need to go into it and run `direnv allow`
From that moment on, a hook defined in `.envrc` will execute each time you enter this project.

It will download all packages defined in  `flake.nix`

Now you can run `task` to see what is available to you.



# task

This project uses go-task, an alternative to GNU make.
You interface with it with a much similar way - eg. `task dev`.

## Available task targets


To list available Taskfile targets, run `task`

If you employ LLMs in your workflow, you may wish to update `AGENTS.md` whenever you add a new target to make your LLM aware of the available tooling.
It is especially recommended for anything that provides a feedback loop - eg. extra static analysis.


# How it works - under the hood

Tools I leverage are:
- `kind` - spawns kube clusters to run e2e/dev env in. See `kind.yaml` file for conf
- `skaffold` - watches code and rebuilds containers immediately when it changes, making the dev env have "hot reload". See `skaffold.yaml`
- `go-task` - Makefile alternative with a more expressive language

