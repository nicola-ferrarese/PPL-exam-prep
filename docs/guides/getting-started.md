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
| Practice | You choose how many, or all. New ones first, then those you have not seen for longest | After each question | No limit. You can continue another day |
| Exam | A random selection, as many as in the real exam | At the end. 75% passes | Limited, also when you close the page |
| Mistakes | Those you got wrong the last time | After each question | As in practice |

In a practice, select an option and press "Check answer" to see the result. Until then you can
change your choice. In an exam you can change your answers until you hand it in.

The numbered boxes above a question lead to every question of the session, and show which ones
you got right. Click "Questions" to hide them. On a phone they start hidden, and the bar stays at the
top of the screen.

"Mark for review" puts a coloured corner on the box of a question, so you find it again before
you finish. It works in every mode.

You can leave a practice at any time. "Continue" on the page of the subject brings you back to
where you were. Starting a new practice in the same subject ends the old one; your answers count
either way.

The questions and their answers come in a different order each time.

A question leaves the mistakes as soon as you answer it correctly, in any mode.

The button ☾ or ☀ at the top switches between dark and light mode, for this device only. Until you use
it, the app follows the setting of the device.

## Change the setup

Copy `.env.example` to `.env`, edit it, and run `make up` again. You can change the
port, open the app to your local network or allow sign-up.

:::warning

This setup has no HTTPS. Before you make it reachable from the internet, read
[Deployment](deployment.md).

:::
