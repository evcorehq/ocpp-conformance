# CitrineOS v2.1.0 results

Recorded Octane run reports against CitrineOS v2.1.0. Each run is one
folder, named by its Octane run id, with `octane.json` and `output.xml`.

`make rig-citrineos` writes a new folder here. Git ignores these folders,
so a local run is never committed by accident. A recorded run is added by
pull request with `git add -f`, with the Octane commit it used
(`rig/octane.commit`).
