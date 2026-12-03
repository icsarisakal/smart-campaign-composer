import { Link } from '@inertiajs/react';
import { Pencil, ShieldCheck, UserPlus } from 'lucide-react';

import type { Permission } from '../../abilities';
import { formatDateTime } from '../../components/charts/format';
import type { PermissionOption } from '../../components/users/PermissionPicker';
import Badge from '../../components/ui/Badge';
import { buttonClass } from '../../components/ui/Button';
import Card from '../../components/ui/Card';
import Table, { td, th } from '../../components/ui/Table';
import AppLayout from '../../layouts/AppLayout';

export interface UserRow {
    id: number;
    name: string;
    email: string;
    is_admin: boolean;
    permissions: Permission[];
    two_factor: boolean;
    must_change_password: boolean;
    last_login_at: string | null;
    deactivated_at: string | null;
}

export default function Index({ users, permissions }: { users: UserRow[]; permissions: PermissionOption[] }) {
    const labels = new Map(permissions.map((p) => [p.name, p.label]));

    return (
        <AppLayout
            title="Kullanıcılar"
            description="Kullanıcıları yönetici ekler. Yeni kullanıcıya geçici şifre e-postayla gider; ilk girişte değiştirmesi istenir. Yetkiler kişi bazındadır."
            actions={
                <Link href="/users/create" className={buttonClass('primary')}>
                    <UserPlus aria-hidden className="size-4" />
                    Kullanıcı ekle
                </Link>
            }
        >
            <Card>
                <Table
                    head={
                        <>
                            <th className={th}>Kullanıcı</th>
                            <th className={th}>Yetkiler</th>
                            <th className={th}>Durum</th>
                            <th className={th}>Son giriş</th>
                            <th className={th}>
                                <span className="sr-only">İşlem</span>
                            </th>
                        </>
                    }
                >
                    {users.map((user) => (
                        <tr key={user.id} className={user.deactivated_at ? 'opacity-60' : undefined}>
                            <td className={td}>
                                <div className="flex flex-col">
                                    <span className="font-medium">{user.name}</span>
                                    <span className="text-xs text-ink-muted">{user.email}</span>
                                </div>
                            </td>
                            <td className={`${td} max-w-md`}>
                                {user.is_admin ? (
                                    <Badge tone="primary">Yönetici · tüm yetkiler</Badge>
                                ) : user.permissions.length === 0 ? (
                                    <span className="text-ink-subtle">Yetki yok</span>
                                ) : (
                                    <span className="text-ink-muted">
                                        {user.permissions.map((p) => labels.get(p) ?? p).join(', ')}
                                    </span>
                                )}
                            </td>
                            <td className={td}>
                                <div className="flex flex-wrap gap-1">
                                    {user.deactivated_at ? (
                                        <Badge tone="danger">Pasif</Badge>
                                    ) : user.must_change_password ? (
                                        <Badge tone="warning">Geçici şifre</Badge>
                                    ) : (
                                        <Badge tone="success">Aktif</Badge>
                                    )}
                                    {user.two_factor && (
                                        <Badge tone="info" icon={ShieldCheck}>
                                            2FA
                                        </Badge>
                                    )}
                                </div>
                            </td>
                            <td className={`${td} whitespace-nowrap text-ink-muted`}>
                                {user.last_login_at ? formatDateTime(user.last_login_at) : '–'}
                            </td>
                            <td className={`${td} text-right`}>
                                <Link href={`/users/${user.id}/edit`} className={buttonClass('ghost', 'sm')}>
                                    <Pencil aria-hidden className="size-3.5" />
                                    Düzenle
                                </Link>
                            </td>
                        </tr>
                    ))}
                </Table>
            </Card>
        </AppLayout>
    );
}
