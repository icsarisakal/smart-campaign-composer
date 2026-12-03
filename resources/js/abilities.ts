import { createMongoAbility, type MongoAbility } from '@casl/ability';
import { Can as CaslCan } from '@casl/react';
import { usePage } from '@inertiajs/react';
import { useMemo } from 'react';

// The server decides who may do what (models/permission.go) and shares the signed-in
// user's permissions with every page. This file turns them into a CASL ability, so
// components ask `ability.can('approve', 'Campaign')` instead of reading permission
// names. Hiding a button only spares the user a 403: every route checks again.

export type Action = 'view' | 'create' | 'edit' | 'approve' | 'send' | 'use' | 'manage';
export type Subject =
    | 'Dashboard'
    | 'Campaign'
    | 'SegmentLab'
    | 'Theme'
    | 'BrandSettings'
    | 'AISettings'
    | 'AuditLog'
    | 'User'
    | 'all';
export type AppAbility = MongoAbility<[Action, Subject]>;

export type Permission =
    | 'dashboard.view'
    | 'campaigns.view'
    | 'campaigns.create'
    | 'campaigns.edit'
    | 'campaigns.approve'
    | 'campaigns.send'
    | 'segments.lab'
    | 'themes.manage'
    | 'settings.brand'
    | 'settings.ai'
    | 'audit.view';

const rules: Record<Permission, [Action, Subject]> = {
    'dashboard.view': ['view', 'Dashboard'],
    'campaigns.view': ['view', 'Campaign'],
    'campaigns.create': ['create', 'Campaign'],
    'campaigns.edit': ['edit', 'Campaign'],
    'campaigns.approve': ['approve', 'Campaign'],
    'campaigns.send': ['send', 'Campaign'],
    'segments.lab': ['use', 'SegmentLab'],
    'themes.manage': ['manage', 'Theme'],
    'settings.brand': ['manage', 'BrandSettings'],
    'settings.ai': ['manage', 'AISettings'],
    'audit.view': ['view', 'AuditLog'],
};

export interface AuthUser {
    id: number;
    name: string;
    email: string;
    is_admin: boolean;
    must_change_password: boolean;
    two_factor: boolean;
}

export interface SharedProps {
    name: string;
    llmMocked: boolean;
    auth?: { user?: AuthUser; permissions?: Permission[] };
    [key: string]: unknown;
}

export function defineAbilityFor(user: AuthUser | undefined, permissions: Permission[] = []): AppAbility {
    if (user?.is_admin) {
        return createMongoAbility<AppAbility>([{ action: 'manage', subject: 'all' }]);
    }

    return createMongoAbility<AppAbility>(
        permissions.filter((p) => p in rules).map((p) => ({ action: rules[p][0], subject: rules[p][1] })),
    );
}

// Can reads the ability AppLayout provides (AbilityProvider), so it works inside the
// layout. useAppAbility builds the ability from the shared props, so a page may call it
// before it renders the layout.
export const Can = CaslCan<AppAbility>;

export function useAppAbility(): AppAbility {
    const auth = usePage<SharedProps>().props.auth;

    return useMemo(() => defineAbilityFor(auth?.user, auth?.permissions), [auth?.user, auth?.permissions]);
}
