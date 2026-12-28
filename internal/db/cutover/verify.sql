-- SPDX-License-Identifier: Apache-2.0

SELECT EXISTS (SELECT 1 FROM pg_trigger WHERE tgrelid = 'public.accounts'::regclass
               AND tgname = 'project_owner' AND tgenabled = 'O' AND tgtype = 5
               AND tgfoid = 'public.project_owner()'::regprocedure)
   AND EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'public.mcp_refusals'::regclass
               AND confrelid = 'public.api_keys'::regclass AND contype = 'f' AND confdeltype = 'n'
               AND convalidated AND conkey = ARRAY[(SELECT attnum FROM pg_attribute
                   WHERE attrelid = 'public.mcp_refusals'::regclass AND attname = 'token_id')])
   AND NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'public.mcp_refusals'::regclass
                   AND confrelid = 'public.api_tokens'::regclass);
