# Google

> **NOTE**: This project is neither maintained nor endorsed by Google.

This repository contains a [Vale-compatible](https://github.com/vale-cli/vale) implementation of the [*Google Developer Documentation Style Guide*](https://developers.google.com/style/) ([CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)).

## Getting Started

To get started, add the package to your configuration file (as shown below) and then run `vale sync`.

```ini
StylesPath = styles
MinAlertLevel = suggestion

Packages = Google

[*]
BasedOnStyles = Vale, Google
```

The style needs Vale 3.4.1 or later. From Vale 3.23.0, `vale sync` installs the
newest release your Vale supports.

See [Packages](https://docs.vale.sh/keys/packages) for more information.

## Customizing

Browse every rule in the [style explorer](https://vale.sh/explorer/google). To fit the style to your project:

- **Switch a rule off, or change its level**, in [your `.vale.ini`](https://docs.vale.sh/topics/styles#switching-rules-on):

  ```ini
  [*.md]
  BasedOnStyles = Vale, Google

  Google.Passive = NO
  Google.Headings = suggestion
  ```

- **Accept your own names and terms** with a [vocabulary](https://docs.vale.sh/keys/vocabularies). Every rule treats its entries as exceptions.

- **Change what a rule matches** by [extending it](https://docs.vale.sh/topics/styles#extending-another-rule) in a style of your own, then switching the original off. This needs Vale 3.20.0 or later:

  ```yaml
  # styles/House/Terms.yml
  extends: Google.WordListCase
  swap-:
    - admin
  ```

- **Decide when to take an update** by [pinning a release](https://docs.vale.sh/guides/stable-builds#pin-your-packages). A new release can add warnings and suggestions.

For general-purpose rules to build a style from, see [Std](https://vale.sh/explorer/std).

## Repository Structure

<dl>
  <dt><a href="https://github.com/vale-cli/Google/tree/master/Google"><code>/Google</code></a></dt>
  <dd>The <a href="http://yaml.org/">YAML</a>-based rule implementations that make up our style.</dd>

  <dt><a href="https://github.com/vale-cli/Google/tree/master/fixtures"><code>/fixtures</code></a></dt>
  <dd>The individual unit tests. Each directory should be named after a rule found in <code>/Google</code> and include its own <code>.vale.ini</code> file that isolates its target rule.</dd>

  <dt><a href="https://github.com/vale-cli/Google/tree/master/testdata"><code>/testdata</code></a></dt>
  <dd>The expected Vale output for each fixture directory, one <code>&lt;Rule&gt;.ct</code> file per fixture. We use <a href="https://github.com/google/go-cmdtest">go-cmdtest</a> to run Vale against each fixture and compare its output. Run the suite with <code>go test ./...</code>; regenerate the expectations after an intentional change with <code>go test ./... -update</code>.</dd>

  <dt><a href="https://github.com/vale-cli/Google/tree/master/coverage"><code>/coverage</code></a></dt>
  <dd>How much of the style guide we implement, tracked topic by topic. Each key is a subtopic set to <code>true</code> or <code>false</code>, optionally followed by a comment naming the rules that implement it. Run <code>go test -v -run TestCoverage ./...</code> to print the current figures; the same test fails if a named rule no longer exists, so a topic can't silently claim coverage it has lost.</dd>
</dl>
