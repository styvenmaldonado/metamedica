import { type RouteRecordRaw } from 'vue-router';
import { type Component } from 'vue';

// --- Interfaces ---

/**
 * Definition of a Menu Item for the Sidebar.
 */
export interface ModuleMenuItem {
    key: string;
    label: string;
    icon?: Component;
    order?: number;         // Lower number = Top of the list
    parentKey?: string;     // If strictly using a flat list with parent refs
    children?: ModuleMenuItem[]; // Or using a nested structure directly
    route?: string;         // If clickable link
    roles?: string[];       // Future RBAC
}

/**
 * Definition of a Feature Module.
 */
export interface AppModule {
    id: string; // Unique Identifier (e.g. 'clients')
    routes: RouteRecordRaw[];
    menuItems?: ModuleMenuItem[];
}

// --- Registry State ---
// (Simple in-memory array for now, could be a Store if dynamic loading is needed later)
const registeredModules: AppModule[] = [];

// --- Public API ---

export function registerModule(module: AppModule) {
    // Avoid duplicates
    if (registeredModules.some(m => m.id === module.id)) {
        console.warn(`Module ${module.id} is already registered.`);
        return;
    }
    registeredModules.push(module);
}

export function getRegisteredRoutes(): RouteRecordRaw[] {
    // Flatten all routes from all modules
    return registeredModules.flatMap(m => m.routes);
}

export function getRegisteredMenuItems(): ModuleMenuItem[] {
    // 1. Collect all valid menu items
    let allItems = registeredModules.flatMap(m => m.menuItems || []);

    // 2. Sort by Order
    allItems.sort((a, b) => (a.order || 99) - (b.order || 99));

    // 3. (Optional) If we used parentKey logic, we would build the tree here.
    // For now, let's assume modules provide pre-constructed trees or simple flat items.
    // If multiple modules contribute to the same "parent" (e.g. Settings), 
    // we might need merging logic. For MVP, flat list + internal children is fine.

    return allItems;
}
