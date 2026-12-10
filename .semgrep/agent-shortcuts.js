// Semgrep test cases for .semgrep/agent-shortcuts.yml

// ruleid: js-test-only-or-skip
test.only("focused", () => {});

// ruleid: js-test-only-or-skip
test.skip("skipped", () => {});

// ruleid: js-test-only-or-skip
describe.only("suite", () => {});

// ruleid: js-test-only-or-skip
it.skip("case", () => {});

// ruleid: js-test-only-or-skip
xit("case", () => {});

// ok: js-test-only-or-skip
test("runs", () => {});

// ok: js-test-only-or-skip
list.skip(2);
