import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

import { listenForErrors } from './errors';

listenForErrors();

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#4F46E5',
    },
});
