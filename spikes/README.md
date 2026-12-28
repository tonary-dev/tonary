# Spikes

A spike is disposable code that answers one question from the [roadmap](../docs/product/roadmap.md). Each lives in `spikes/<slug>/` with a `README.md` that states the question, how to run the experiment, what was observed and the decision it recommends.

A spike builds on its own: give it its own Go module or build files, and import nothing from it elsewhere. `./check` does not cover spikes. When its decision is recorded, delete the code and keep the findings in the decision record, unless the README says why the code is worth keeping.
