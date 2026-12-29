# My Wishes

## Purpose

My Wishes lets people share wish lists for an occasion with friends and family. Guests can coordinate gifts while keeping the choice of gift a surprise.

## Users

The list owner has an account and decides who receives a guest link. Anyone with that link can open the shared list without an account.

## What it does

Owners add wishes with a quantity, price, picture or shop link. They can replace a guest link or turn it off.

Guests can reserve pieces or pledge money toward a single item with a price. They arrange payment themselves. A guest can ask the owner a question in a private comment. Other guests see neither the question nor the reply.

## What it does not do

An assistant cannot share or delete a list. Its token works only at the [MCP endpoint](decisions/0001-mcp-endpoint-behind-api-tokens.md).

Email links confirm addresses and account deletion. An owner who needs a password reset contacts the operator for a [server reset](decisions/0002-reset-a-password-with-a-server-command.md).

## Basics

- The owner view shows no reservations, pledges or names attached to them. The same rule applies to assistants.
- The guest view shows availability and pledges to anyone with the link, even when the owner opens it.
- A browser cookie identifies the guest who can change a reservation or pledge.
- A comment shows the owner its text and the name the guest supplies for that comment.
