import { ref, watch, type Ref, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { searchTypesense } from '@/services/searchApi';

interface UseAuthSearchOptions {
    domain: string;
    initialQuery?: string;
    initialPage?: number;
    initialPerPage?: number;
    filters?: Ref<string | undefined>;
    debounceMs?: number;
    scope?: { tenant_id?: string };
}

export function useAuthSearch<T = any>({
    domain,
    initialQuery = '*',
    initialPage = 1,
    initialPerPage = 20,
    filters,
    debounceMs = 300,
    scope
}: UseAuthSearchOptions) {
    const route = useRoute();
    const router = useRouter();

    // Initialize from URL or defaults
    const getUrlQuery = () => (route.query.q as string) || initialQuery;
    const getUrlPage = () => parseInt(route.query.p as string) || initialPage;

    const query = ref(getUrlQuery());
    const page = ref(getUrlPage());
    const perPage = ref(initialPerPage);
    const results = ref<T[]>([]) as Ref<T[]>;
    const total = ref(0);
    const loading = ref(false);
    const error = ref<string | null>(null);

    let searchTimeoutId: ReturnType<typeof setTimeout> | null = null;
    let urlTimeoutId: ReturnType<typeof setTimeout> | null = null;

    const performSearch = async () => {
        loading.value = true;
        error.value = null;

        try {
            const response = await searchTypesense<T>(domain, {
                q: query.value || '*',
                filter_by: filters?.value,
                page: page.value,
                per_page: perPage.value,
                scope: scope
            });
            results.value = response.data;
            total.value = response.total;
        } catch (err: any) {
            console.error(`useAuthSearch (${domain}) error:`, err);
            error.value = err.message || 'Error executing search';
            results.value = [];
            total.value = 0;
        } finally {
            loading.value = false;
        }
    };

    const updateUrl = () => {
        if (urlTimeoutId) clearTimeout(urlTimeoutId);
        urlTimeoutId = setTimeout(() => {
            const newQuery = { ...route.query };

            // Sync search params
            if (query.value && query.value !== '*') newQuery.q = query.value;
            else delete newQuery.q;

            if (page.value > 1) newQuery.p = page.value.toString();
            else delete newQuery.p;

            // Push to router with replace to avoid history cluttering during typing
            router.replace({ query: newQuery }).catch(() => { });
        }, 500); // 500ms debounce for URL updates
    };

    const debouncedSearch = () => {
        if (searchTimeoutId) clearTimeout(searchTimeoutId);
        searchTimeoutId = setTimeout(() => {
            performSearch();
        }, debounceMs);
    };

    // Watch for internal changes -> Update URL and Search
    watch(query, () => {
        page.value = 1;
        updateUrl();
        debouncedSearch();
    });

    watch(page, (newPage, oldPage) => {
        if (newPage !== oldPage) {
            updateUrl();
            performSearch();
        }
    });

    if (filters) {
        watch(filters, () => {
            page.value = 1;
            updateUrl();
            debouncedSearch();
        });
    }

    // Watch for external URL changes (e.g. Back button)
    watch(() => route.query, (newQuery) => {
        const q = (newQuery.q as string) || initialQuery;
        const p = parseInt(newQuery.p as string) || initialPage;

        if (query.value !== q) query.value = q;
        if (page.value !== p) page.value = p;
    });

    onMounted(() => {
        performSearch();
    });

    return {
        query,
        page,
        perPage,
        results,
        total,
        loading,
        error,
        refresh: performSearch
    };
}
