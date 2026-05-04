(function() {
    let toastListenerInitialized = false;
    let notyfInstance = null;

    function getNotyfInstance() {
        if (notyfInstance !== null) {
            return notyfInstance;
        }

        if (typeof window.Notyf !== "function") {
            return null;
        }

        notyfInstance = new window.Notyf({
            duration: 2200,
            position: { x: "right", y: "top" },
        });

        return notyfInstance;
    }

    function resolveToastDetail(event) {
        if (!event || typeof event.detail !== "object" || event.detail === null) {
            return {};
        }

        if (typeof event.detail.value === "object" && event.detail.value !== null) {
            return event.detail.value;
        }

        return event.detail;
    }

    function handleShowToast(event) {
        const notyf = getNotyfInstance();
        if (!notyf) {
            return;
        }

        const detail = resolveToastDetail(event);
        const message = typeof detail.message === "string" ? detail.message.trim() : "";
        const toastType = typeof detail.type === "string" ? detail.type : "success";

        if (!message) {
            return;
        }

        if (toastType === "error") {
            notyf.error(message);
            return;
        }

        notyf.success(message);
    }

    function initGlobalToastListener() {
        if (toastListenerInitialized || !document.body) {
            return;
        }

        document.body.addEventListener("ui:showToast", handleShowToast);
        toastListenerInitialized = true;
    }

    if (document.readyState === "loading") {
        document.addEventListener("DOMContentLoaded", initGlobalToastListener);
    } else {
        initGlobalToastListener();
    }
})();
