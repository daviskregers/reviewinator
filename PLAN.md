# Reviewinator

This will be a cli tool for getting github pull-request comments and dumping them into a markdown file intended for AI agents to read.

## Inputs

- A link to Pull Request e.g. https://github.com/daviskregers/some-repository/pull/1234
- A path to save the markdown file in

## How it works

- User provides the pullrequest link via arguments like `reviewnator https://github.com/daviskregers/some-repository/pull/1234`
- A menu pops up with some previous locations for saving markdown files
    - You should be able to navigate through it using both arrows and j/k
    - You should be able to search/filter the list of items by starting to type (fuzzy search)
    - You should be able to create a new item
    - If the provided directory doesn't exist, we create it recursively
- Once we have gotten both of the inputs, we read the pull-request using `gh-cli` and get all of the unresolved threads and the locations to the code they are referring to.
- Dump them all in a markdown file which is saved in the previously set directory. The filename should be `{timestamp}-{pr_id}-{pr_title}.md`

## Some constraints

- This tool should work on both macOs and linux.
