# auth

Who is signed in, and what they may do.

|                |                                                              |
| -------------- | ------------------------------------------------------------ |
| `session.ts`   | the access token, in memory, renewed when it runs out        |
| `me.ts`        | `useMe()`: the person                                        |
| `can.tsx`      | `<Can op="openTicket">`: shows its children to those who may |
| `idle.ts`      | signs out after 30 minutes of nothing                        |
| `SignedIn.tsx` | sends anyone else to the sign-in page                        |

`Can` goes by role, for a whole kind of page. What may be done to _this_ record
comes with the record, in its `can`, from the voter. Either way the server decides
again: hiding a button is politeness, not security.
