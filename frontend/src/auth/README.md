# auth

This folder contains the session of the user and the functions that check permissions.

|                |                                                                                       |
| -------------- | ------------------------------------------------------------------------------------- |
| `session.ts`   | the access token, which is kept in memory and renewed when it expires                 |
| `me.ts`        | `useMe()`, which returns the user, and `useSignedIn()` for the public pages           |
| `can.tsx`      | `<Can op="openTicket">`, which shows its contents to users who may call the operation |
| `idle.ts`      | signs the user out after 30 minutes of inactivity                                     |
| `SignedIn.tsx` | redirects visitors who are not signed in to the sign-in page                          |

`Can` checks the roles of a user. Permissions for a particular record are returned by the voter, in the `can` field of the record. The
server checks the permissions again for each request, so hiding a button is a convenience for the user.
