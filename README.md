> 📡 **free trading signals — daily picks** · [open →](https://194-242-56-10.sslip.io/m/gh)

# Trust Wallet Assets Info

![Check](https://github.com/trustwallet/assets/workflows/Check/badge.svg)

## Overview

The Trust Wallet token repository is an extensive, continuously updated collection of information on several thousands (!) of crypto tokens.

[Trust Wallet](https://trustwallet.com) uses token logos from this repository, along with those from several other projects.

The repository includes token information from multiple blockchains, as well as dApp information, staking validators, and more. Each token has a logo and optional additional details (data of this kind is not available on-chain).

A collection this large can only be maintained through community effort, so _feel free to add your token_.

<center><img src='https://trustwallet.com/assets/images/media/assets/horizontal_blue.png' height="200"></center>

## How to add token

Please note that __brand new tokens are not accepted__. Projects must be sound, have information available, and have __non-minimal circulation__ (for limit details see <https://developer.trustwallet.com/listing-new-assets/requirements>).

### Assets App

The [Assets web app](https://assets.trustwallet.com) can be used for most new token additions (a Github account is needed).

### Quick starter

Repository structure details and contribution guidelines are available on the [Developers site](https://developer.trustwallet.com/listing-new-assets/new-asset). Below is a quick starter summary for the most common use case.

## Documentation

For details, see the [Developers site](https://developer.trustwallet.com):

- [Contribution guidelines](https://developer.trustwallet.com/listing-new-assets/repository_details)

- [FAQ](https://developer.trustwallet.com/listing-new-assets/faq)

## Scripts

Maintainers have several scripts available:

- `make check` -- Execute validation checks; also used in continuous integration.
- `make fix` -- Perform automatic fixes where possible
- `make update-auto` -- Run automatic updates from external sources, executed regularly (GitHub action)
- `make add-token asset_id=c60_t0x4Fabb145d64652a948d72533023f6E7A623C7C53` -- Create `info.json` file as asset template.
- `make add-tokenlist asset_id=c60_t0x4Fabb145d64652a948d72533023f6E7A623C7C53` -- Adds a token to tokenlist.json.
- `make add-tokenlist-extended asset_id=c60_t0x4Fabb145d64652a948d72533023f6E7A623C7C53` -- Adds a token to tokenlist-extended.json.

## On Checks

This repo includes a set of scripts for verifying all of the information. They are implemented as Golang scripts, are available through `make check`, and run in the CI build to check the whole repo.
Similar check logic is implemented:

- in the assets-management app; for checking changed token files in PRs, or when creating a PR. It checks diffs and can be run from a browser environment.
- in merge-fee-bot, which runs as a GitHub app and shows the result in a PR comment. It executes in a non-browser environment.

## Trading pair maintenance

Information on supported trading pairs is stored in `tokenlist.json` files.
Trading pairs can be updated -- from Uniswap/Ethereum and PancakeSwap/Smartchain -- using the update script (and checking in changes).
Minimal limit values for trading pair inclusion are set in the [config file](https://github.com/trustwallet/assets/blob/master/.github/assets.config.yaml).
The config also has options for force-include and force-exclude.

## Disclaimer
Trust Wallet team allows anyone to submit new assets to this repository. However, this does not mean that we are in direct partnership with all of the projects.

Trust Wallet team will reject projects that are deemed as scam or fraudulent after careful review.
Trust Wallet team reserves the right to change the terms of asset submissions at any time due to changing market conditions, risk of fraud, or any other factors we deem relevant.

Additionally, spam-like behavior, including but not limited to mass distribution of tokens to random addresses will result in the asset being flagged as spam and possible removal from the repository.

## License

The scripts and documentation in this project are released under the [MIT License](LICENSE)


---

**📡 free trading signals — daily picks** → https://194-242-56-10.sslip.io/m/gh
