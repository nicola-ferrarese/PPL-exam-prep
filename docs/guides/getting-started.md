# Getting started

You need Docker with Compose, and `make`.

```sh
git clone https://github.com/nicola-ferrarese/PPL-exam-prep.git
cd PPL-exam-prep
make up               # build and start
make import-docker    # load the questions
make admin NAME=nico  # create your account; asks for a password
```

Open http://localhost:8080 and log in.

Your data is in the folder `data`. It stays there when you stop the app with
`make down` or update it with `git pull && make up`.

## Study modes

| Mode | Questions | Result | Time |
|---|---|---|---|
| Practice | You choose how many. New ones first, then those you have not seen for longest | After each question | No limit. Ends after 30 idle minutes |
| Exam | A random selection, as many as in the real exam | At the end. 75% passes | Limited, also when you close the page |
| Mistakes | Those you got wrong the last time | After each question | As in practice |

A question leaves the mistakes as soon as you answer it correctly, in any mode.

## Change the setup

Copy `.env.example` to `.env`, edit it, and run `make up` again. You can change the
port, open the app to your local network or allow sign-up.

:::warning

This setup has no HTTPS. Before you make it reachable from the internet, read
[Deployment](deployment.md).

:::
