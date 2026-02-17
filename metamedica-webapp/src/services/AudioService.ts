import notificationSoundUrl from '@/assets/notify-pop.mp3';

class AudioService {
    private static instance: AudioService;
    private audio: HTMLAudioElement | null = null;
    private isMuted: boolean = false;

    private constructor() {
        this.initAudio();
        this.setupInteractionListener();
    }

    private setupInteractionListener() {
        const unlock = () => {
            if (this.audio) {
                // Try to play and immediately pause to "warm up" the audio context
                this.audio.play().then(() => {
                    this.audio?.pause();
                    if (this.audio) this.audio.currentTime = 0;
                }).catch(() => { });
            }
            // Remove listeners once triggered
            window.removeEventListener('click', unlock);
            window.removeEventListener('keydown', unlock);
            window.removeEventListener('touchstart', unlock);
        };

        window.addEventListener('click', unlock);
        window.addEventListener('keydown', unlock);
        window.addEventListener('touchstart', unlock);
    }

    private initAudio() {
        try {
            this.audio = new Audio(notificationSoundUrl);
            this.audio.load();
        } catch (e) {
            console.error('AudioService: Failed to initialize audio', e);
        }
    }

    public static getInstance(): AudioService {
        if (!AudioService.instance) {
            AudioService.instance = new AudioService();
        }
        return AudioService.instance;
    }

    public async playNotification() {
        if (this.isMuted) return;

        // Resilience: Re-init if null
        if (!this.audio) {
            this.initAudio();
        }

        if (!this.audio) return;

        try {
            this.audio.currentTime = 0;
            await this.audio.play();
            console.log('AudioService: Played notification sound');
        } catch (e) {
            console.warn('AudioService: Playback failed. Attempting to reload and play.', e);
            // Retry once with a fresh instance, sometimes fixes "stuck" elements
            try {
                this.audio = new Audio(notificationSoundUrl);
                await this.audio.play();
                console.log('AudioService: Retry successful');
            } catch (retryError) {
                console.error('AudioService: Retry playback failed (Autoplay blocked?)', retryError);
            }
        }
    }

    public setMuted(muted: boolean) {
        this.isMuted = muted;
    }

    public toggleMute() {
        this.isMuted = !this.isMuted;
        return this.isMuted;
    }
}

export const audioService = AudioService.getInstance();
